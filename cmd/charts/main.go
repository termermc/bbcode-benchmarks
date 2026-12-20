// Command charts writes the charts and the Markdown summary from benchmark results, without running the benchmarks
// again. Run it from the repository root:
//
//	cat results-go.txt results-other.txt | go run ./cmd/charts
//
// cmd/bench runs every benchmark and then does the same.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/termermc/bbcode-benchmarks/internal/report"
	"github.com/termermc/bbcode-benchmarks/posts"
)

func main() {
	out := flag.String("o", "charts", "directory to write the charts to")
	stats := flag.String("stats", "results.md", "file to write the summary to, or empty to skip it")
	flag.Parse()

	r, err := report.Parse(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	r.Exclude(posts.Unsupported)
	paths, err := r.WriteCharts(*out)
	if err != nil {
		log.Fatal(err)
	}
	if *stats != "" {
		env := environment(*stats)
		f, err := os.Create(*stats)
		if err != nil {
			log.Fatal(err)
		}
		if err := r.WriteStats(f, env); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		paths = append(paths, *stats)
	}
	for _, p := range paths {
		fmt.Println("wrote", p)
	}
}

// environment returns the environment that an earlier summary describes, since only cmd/bench, which ran the
// benchmarks, knows it.
func environment(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var env []string
	in := false
	for _, line := range strings.Split(string(b), "\n") {
		switch {
		case line == "## Environment":
			in = true
		case strings.HasPrefix(line, "#"):
			in = false
		case in && strings.HasPrefix(line, "- "):
			env = append(env, strings.TrimPrefix(line, "- "))
		}
	}
	return env
}
