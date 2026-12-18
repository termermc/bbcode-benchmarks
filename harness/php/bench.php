<?php

// Benchmarks one PHP library the same way as the Go benchmarks, printing the results in Go's format so that cmd/charts
// can read them. bench-php runs it for each library in a new process, so that none of them affects another.
//
// Usage: php bench.php library [-outputs] [-count n] [-benchtime s] kinds.txt corpus.txt|-
//
// Each library is set up once, outside the timing, and reused for every post. Since PHP starts afresh for each web
// request, this is the best that a library can do, rather than what it does in a page that shows one post.

declare(strict_types=1);

// Some of the libraries are older than this version of PHP, which only deprecates what they do.
error_reporting(E_ALL & ~E_DEPRECATED);
ini_set('memory_limit', '-1');

require __DIR__ . '/vendor/autoload.php';

$contenders = require __DIR__ . '/contenders.php';

function fail(string $message): never
{
	fwrite(STDERR, "bench.php: $message\n");
	exit(1);
}

/** Reads posts written by posts.WriteFile: a name, a newline, a length, a newline, the post and a newline. */
function readPosts(string $path): array
{
	$f = fopen($path, 'rb') ?: fail("can't open $path");
	$posts = [];
	while (($name = fgets($f)) !== false) {
		$len = (int) fgets($f);
		$src = $len > 0 ? stream_get_contents($f, $len) : '';
		if (strlen($src) !== $len || fgetc($f) !== "\n") {
			fail("$path is truncated");
		}
		$posts[] = [rtrim($name, "\n"), $src];
	}
	return $posts;
}

/** Prints one result line for each of $count measurements, in which an operation renders every post. */
function measure(string $label, Closure $render, array $srcs, int $count, float $benchtime): void
{
	$bytes = array_sum(array_map(strlen(...), $srcs));
	for ($k = 0; $k < $count; $k++) {
		$n = 1;
		for (;;) {
			$start = hrtime(true);
			for ($i = 0; $i < $n; $i++) {
				foreach ($srcs as $src) {
					$render($src);
				}
			}
			$t = (hrtime(true) - $start) / 1e9;
			if ($t >= $benchtime) {
				break;
			}
			// Like Go: aim 20% past the bench time, growing at most 100 times, and at least by one.
			$n = max($n + 1, (int) min($n * 100, $n * $benchtime * 1.2 / $t));
		}
		printf("Benchmark%s\t%d\t%.1f ns/op\t%.2f MB/s\t%.0f posts/s\n", $label, $n, $t * 1e9 / $n,
			$bytes * $n / $t / 1e6, count($srcs) * $n / $t);
	}
}

$lib = $argv[1] ?? '';
$outputs = false;
$count = 5;
$benchtime = 0.5;
$paths = [];
for ($i = 2; $i < $argc; $i++) {
	match ($argv[$i]) {
		'-outputs' => $outputs = true,
		'-count' => $count = (int) $argv[++$i],
		'-benchtime' => $benchtime = (float) $argv[++$i],
		default => $paths[] = $argv[$i],
	};
}
if (!isset($contenders[$lib]) || count($paths) !== 2) {
	fail('usage: library [-outputs] [-count n] [-benchtime s] kinds.txt corpus.txt|-');
}

$render = $contenders[$lib]();
$name = $lib . '_(PHP)';
$kinds = readPosts($paths[0]);

if ($outputs) {
	foreach ($kinds as [$kind, $src]) {
		echo "--- $kind / $name:\n", $render($src), "\n";
	}
	exit;
}

foreach ($kinds as [$kind, $src]) {
	measure("Compare/$kind/$name", $render, [$src], $count, $benchtime);
}
if ($paths[1] !== '-') {
	measure("Corpus/$name", $render, array_column(readPosts($paths[1]), 1), $count, $benchtime);
}
