/*
 * bench.h measures C and C++ libraries the same way as the Go benchmarks, and prints the results in Go's format so that
 * cmd/charts can read them.
 *
 * Each library is a contender: make() creates its state once per benchmark, so that libraries which can reuse state
 * between posts get to do so, and render() turns one post into HTML. The HTML is in a buffer from malloc, which is freed
 * inside the timed loop, or, for borrowed contenders, in memory that the contender keeps until its next call, so that
 * it isn't copied only to be freed. Like Go's benchmarks, each measurement runs enough times to take at least the bench time.
 *
 * A harness calls bench_main, which takes these arguments:
 *
 *	-outputs        print what each contender makes of each kind of post, instead of benchmarking
 *	-count n        measure each benchmark n times (default 5)
 *	-benchtime s    run each measurement for at least s seconds (default 0.5)
 *	kinds.txt       the kinds of post, written by cmd/bench
 *	corpus.txt      the anonymized forum posts, written by cmd/bench, or "-" to skip them
 */
#ifndef BENCH_H
#define BENCH_H

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

typedef struct {
	char *name;
	char *src;
	size_t len;
} bench_post;

typedef struct {
	bench_post *items;
	size_t n;
} bench_posts;

typedef struct {
	/* The name in the results. Spaces are written as "_", which cmd/charts turns back into spaces. */
	const char *name;

	void *(*make)(void);

	/* Returns the HTML, from malloc, and its length in *out_len. Parse-only contenders may return NULL. */
	char *(*render)(void *state, const char *src, size_t len, size_t *out_len);

	/* Whether render() returns memory that the contender keeps, rather than memory from malloc. */
	int borrowed;
} bench_contender;

static void bench_fail(const char *what, const char *detail) {
	fprintf(stderr, "%s: %s\n", what, detail);
	exit(1);
}

static void *bench_malloc(size_t n) {
	void *p = malloc(n ? n : 1);
	if (!p) {
		bench_fail("malloc", "out of memory");
	}
	return p;
}

/* bench_read reads posts written by posts.WriteFile: a name, a newline, a length, a newline, the post and a newline. */
static bench_posts bench_read(const char *path) {
	bench_posts ps = {NULL, 0};
	size_t cap = 0;
	FILE *f = fopen(path, "rb");
	if (!f) {
		bench_fail("can't open", path);
	}
	char line[4096];
	while (fgets(line, sizeof line, f)) {
		bench_post p;
		line[strcspn(line, "\n")] = 0;
		p.name = (char *)bench_malloc(strlen(line) + 1);
		strcpy(p.name, line);
		if (!fgets(line, sizeof line, f)) {
			bench_fail("truncated", path);
		}
		p.len = strtoul(line, NULL, 10);
		p.src = (char *)bench_malloc(p.len + 1);
		if (fread(p.src, 1, p.len, f) != p.len || fgetc(f) != '\n') {
			bench_fail("truncated", path);
		}
		p.src[p.len] = 0;
		if (ps.n == cap) {
			cap = cap ? cap * 2 : 64;
			ps.items = (bench_post *)realloc(ps.items, cap * sizeof *ps.items);
			if (!ps.items) {
				bench_fail("realloc", "out of memory");
			}
		}
		ps.items[ps.n++] = p;
	}
	fclose(f);
	return ps;
}

static double bench_now(void) {
	struct timespec ts;
	clock_gettime(CLOCK_MONOTONIC, &ts);
	return (double)ts.tv_sec + (double)ts.tv_nsec / 1e9;
}

/* bench_run renders every post n times and returns the seconds taken. */
static double bench_run(const bench_contender *c, void *state, const bench_post *posts, size_t count, long n) {
	double start = bench_now();
	for (long i = 0; i < n; i++) {
		for (size_t j = 0; j < count; j++) {
			size_t out_len;
			char *out = c->render(state, posts[j].src, posts[j].len, &out_len);
			if (!c->borrowed) {
				free(out);
			}
		}
	}
	return bench_now() - start;
}

/* bench_measure prints one result line for each of count measurements, in which an operation renders every post. */
static void bench_measure(const char *label, const bench_contender *c, const bench_post *posts, size_t n_posts,
		int count, double benchtime) {
	size_t bytes = 0;
	for (size_t j = 0; j < n_posts; j++) {
		bytes += posts[j].len;
	}
	void *state = c->make();
	for (int k = 0; k < count; k++) {
		long n = 1;
		double t;
		for (;;) {
			t = bench_run(c, state, posts, n_posts, n);
			if (t >= benchtime || n >= 1000000000L) {
				break;
			}
			/* Like Go: aim 20% past the bench time, growing at most 100 times, and at least by one. */
			double want = t > 0 ? (double)n * benchtime * 1.2 / t : (double)n * 100;
			long next = want > (double)n * 100 ? n * 100 : (long)want;
			n = next > n ? next : n + 1;
		}
		printf("Benchmark%s\t%ld\t%.1f ns/op\t%.2f MB/s\t%.0f posts/s\n", label, n, t * 1e9 / (double)n,
				(double)bytes * (double)n / t / 1e6, (double)n_posts * (double)n / t);
		fflush(stdout);
	}
}

static int bench_main(int argc, char **argv, const char *group, const bench_contender *contenders, size_t n) {
	int outputs = 0, count = 5;
	double benchtime = 0.5;
	const char *paths[2] = {NULL, NULL};
	int n_paths = 0;
	for (int i = 1; i < argc; i++) {
		if (!strcmp(argv[i], "-outputs")) {
			outputs = 1;
		} else if (!strcmp(argv[i], "-count") && i + 1 < argc) {
			count = atoi(argv[++i]);
		} else if (!strcmp(argv[i], "-benchtime") && i + 1 < argc) {
			benchtime = atof(argv[++i]);
		} else if (n_paths < 2) {
			paths[n_paths++] = argv[i];
		} else {
			bench_fail("unexpected argument", argv[i]);
		}
	}
	if (n_paths != 2) {
		bench_fail("usage", "[-outputs] [-count n] [-benchtime s] kinds.txt corpus.txt|-");
	}
	bench_posts kinds = bench_read(paths[0]);

	if (outputs) {
		for (size_t i = 0; i < kinds.n; i++) {
			for (size_t j = 0; j < n; j++) {
				void *state = contenders[j].make();
				size_t len = 0;
				char *out = contenders[j].render(state, kinds.items[i].src, kinds.items[i].len, &len);
				printf("--- %s / %s:\n%.*s\n", kinds.items[i].name, contenders[j].name, (int)len, out ? out : "");
				if (!contenders[j].borrowed) {
					free(out);
				}
			}
		}
		return 0;
	}

	char label[512];
	for (size_t i = 0; i < kinds.n; i++) {
		for (size_t j = 0; j < n; j++) {
			snprintf(label, sizeof label, "%s/%s/%s", group, kinds.items[i].name, contenders[j].name);
			bench_measure(label, &contenders[j], &kinds.items[i], 1, count, benchtime);
		}
	}
	if (strcmp(paths[1], "-") != 0) {
		bench_posts corpus = bench_read(paths[1]);
		for (size_t j = 0; j < n; j++) {
			snprintf(label, sizeof label, "Corpus/%s", contenders[j].name);
			bench_measure(label, &contenders[j], corpus.items, corpus.n, count, benchtime);
		}
	}
	return 0;
}

#endif
