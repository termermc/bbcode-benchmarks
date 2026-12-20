// Command bench runs every benchmark in the image built from the Dockerfile, one at a time, and writes the results,
// the charts and a summary. bench-docker.sh builds the image and runs it; this command doesn't work outside it.
//
// It writes, into the output directory:
//
//	results-go.txt     the Go benchmarks' results
//	results-other.txt  the C, C++, Rust, PHP and JavaScript benchmarks' results, in Go's format
//	results.md         a summary, with the machine and the versions of every tool and library
//	charts/            the charts
//
// With -outputs, it prints what each library makes of each kind of post instead. With -only, it runs some of the
// benchmark binaries, such as bench-php, and puts their results in place of the same benchmarks' in the files.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/termermc/bbcode-benchmarks/internal/report"
	"github.com/termermc/bbcode-benchmarks/posts"
)

// Where the Dockerfile puts things.
const (
	root     = "/bench"
	bin      = root + "/bin"
	versions = root + "/versions"
)

// harness is a benchmark binary for libraries in another language.
type harness struct {
	name   string
	env    []string
	corpus bool // whether it renders the forum posts, or only the kinds of post
}

var harnesses = []harness{
	{"pecl", nil, true},
	{"bbcodelib", nil, true},
	{"bench-stable", nil, true},
	{"bench-nightly", nil, true},
	{"bbcpp", nil, false},
	{"bench-stable", []string{"BENCH_GROUP=Parse"}, false},
	{"bench-php", nil, true},
	{"bench-js", nil, true},
}

// goTest is the Go benchmarks' name for -only. Their binaries have it too, followed by "." and the seed of the layout
// that they were linked with, counting from 1.
const goTest = "go.test"

func main() {
	log.SetFlags(0)
	log.SetPrefix("bench: ")
	count := flag.Int("count", 10, "number of rounds, each of which runs every benchmark once")
	benchtime := flag.Duration("benchtime", 500*time.Millisecond, "minimum time for each run of a benchmark")
	out := flag.String("out", "/out", "directory to write the results to")
	outputs := flag.Bool("outputs", false, "print what each library makes of each kind of post, instead of benchmarking")
	only := flag.String("only", "", "comma-separated binaries to run, of "+strings.Join(binaries(), ", ")+
		", keeping the other results")
	flag.Parse()
	selected := binaries()
	if *only != "" {
		selected = strings.Split(*only, ",")
		for _, name := range selected {
			if !slices.Contains(binaries(), name) {
				log.Fatalf("no benchmark binary named %q: there are %s", name, strings.Join(binaries(), ", "))
			}
		}
	}

	if _, err := os.Stat(bin); err != nil {
		log.Fatal("this only runs in the image built from the Dockerfile: use bench-docker.sh")
	}

	layouts := goLayouts()
	if len(layouts) == 0 {
		log.Fatal("the image has no Go benchmarks")
	}

	// The harnesses for other languages read the posts from files.
	tmp, err := os.MkdirTemp("", "bench")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	kinds, corpus := filepath.Join(tmp, "kinds.txt"), filepath.Join(tmp, "corpus.txt")
	srcs, err := posts.LoadCorpus(filepath.Join(root, posts.CorpusPath))
	if err != nil {
		log.Fatal(err)
	}
	var unnamed []posts.Post
	for _, src := range srcs {
		unnamed = append(unnamed, posts.Post{Src: src})
	}
	if err := posts.WriteFile(kinds, posts.Kinds); err != nil {
		log.Fatal(err)
	}
	if err := posts.WriteFile(corpus, unnamed); err != nil {
		log.Fatal(err)
	}

	// Each round runs every benchmark once, so that anything else the machine is doing slows down every library a
	// little, rather than one library a lot, and each library's median comes from runs spread over the whole time.
	goArgs := []string{"-test.run", "^$", "-test.bench", ".", "-test.cpu", "1", "-test.count", "1",
		"-test.benchtime", benchtime.String()}
	otherArgs := []string{"-count", "1", "-benchtime", strconv.FormatFloat(benchtime.Seconds(), 'f', -1, 64)}
	rounds := *count
	if *outputs {
		goArgs = []string{"-test.run", "Outputs", "-test.v"}
		otherArgs = []string{"-outputs"}
		rounds = 1
	}

	var goResults, otherResults bytes.Buffer
	for i := range rounds {
		if !*outputs {
			step(fmt.Sprintf("Round %d of %d", i+1, rounds))
		}
		// A larger heap than Go's default means fewer garbage collections, which helps the libraries that allocate
		// the most. Each round uses the next layout, so that no library's results depend on where the linker happened
		// to put its functions.
		if slices.Contains(selected, goTest) {
			if err := run(&goResults, []string{"GOGC=400"}, layouts[i%len(layouts)], goArgs...); err != nil {
				log.Fatal(err)
			}
		}
		for _, h := range harnesses {
			if !slices.Contains(selected, h.name) {
				continue
			}
			c := corpus
			if !h.corpus {
				c = "-"
			}
			args := slices.Concat(otherArgs, []string{kinds, c})
			if err := run(&otherResults, h.env, filepath.Join(bin, h.name), args...); err != nil {
				log.Fatal(err)
			}
		}
	}
	if *outputs {
		return
	}

	step("Results")
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	write := func(name string, b []byte) {
		path := filepath.Join(*out, name)
		if err := os.WriteFile(path, b, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", path)
	}
	if *only != "" {
		keepOthers(filepath.Join(*out, "results-go.txt"), &goResults)
		keepOthers(filepath.Join(*out, "results-other.txt"), &otherResults)
	}
	write("results-go.txt", goResults.Bytes())
	write("results-other.txt", otherResults.Bytes())

	r, err := report.Parse(io.MultiReader(&goResults, &otherResults))
	if err != nil {
		log.Fatal(err)
	}
	r.Exclude(posts.Unsupported)
	paths, err := r.WriteCharts(filepath.Join(*out, "charts"))
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range paths {
		fmt.Println("wrote", p)
	}
	env := environment()
	runs := fmt.Sprintf("%d rounds, each of which ran", *count)
	if *count == 1 {
		runs = "One round, which ran"
	}
	env = append(env, fmt.Sprintf("%s every benchmark once, for at least %v", runs, *benchtime))
	if slices.Contains(selected, goTest) {
		env = append(env, fmt.Sprintf("Function layouts used for the Go benchmarks, one per round: %d",
			min(*count, len(layouts))))
	}
	var md bytes.Buffer
	if err := r.WriteStats(&md, env); err != nil {
		log.Fatal(err)
	}
	write("results.md", md.Bytes())
}

// goLayouts returns the paths of the Go benchmarks' binaries, which differ only in the order of their functions.
func goLayouts() []string {
	var paths []string
	for seed := 1; ; seed++ {
		path := filepath.Join(bin, fmt.Sprintf("%s.%d", goTest, seed))
		if _, err := os.Stat(path); err != nil {
			return paths
		}
		paths = append(paths, path)
	}
}

// binaries returns the names of the benchmark binaries.
func binaries() []string {
	names := []string{goTest}
	for _, h := range harnesses {
		if !slices.Contains(names, h.name) {
			names = append(names, h.name)
		}
	}
	return names
}

// keepOthers puts the results in the file at path before the new ones, without those for benchmarks that ran again.
func keepOthers(path string, results *bytes.Buffer) {
	old, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	ran := map[string]bool{}
	for line := range strings.Lines(results.String()) {
		if f := strings.Fields(line); len(f) > 0 && strings.HasPrefix(f[0], "Benchmark") {
			ran[f[0]] = true
		}
	}
	var all bytes.Buffer
	for line := range strings.Lines(string(old)) {
		if f := strings.Fields(line); len(f) == 0 || !ran[f[0]] {
			all.WriteString(line)
		}
	}
	all.Write(results.Bytes())
	*results = all
}

func step(s string) {
	fmt.Printf("\n== %s\n\n", s)
}

// run runs a benchmark binary in the image's root directory, where the Go benchmarks find the forum posts, writing its
// output both to the terminal and to w.
func run(w io.Writer, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = io.MultiWriter(os.Stdout, w)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return nil
}

// environment describes the machine, and the tools and libraries that the Dockerfile recorded in the versions
// directory.
func environment() []string {
	env := []string{"CPU: " + cpu(), "Kernel: " + kernel()}
	files, _ := filepath.Glob(filepath.Join(versions, "*"))
	slices.Sort(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if line != "" && !slices.Contains(env, line) {
				env = append(env, line)
			}
		}
	}
	return env
}

func cpu() string {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
				return fmt.Sprintf("%s, %d threads", strings.TrimSpace(v), runtime.NumCPU())
			}
		}
	}
	return fmt.Sprintf("%s, %d threads", runtime.GOARCH, runtime.NumCPU())
}

func kernel() string {
	out, err := exec.Command("uname", "-sr").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}
