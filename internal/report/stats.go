package report

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
)

// WriteStats writes the results as Markdown tables of medians. Each line of env describes the machine and the tools
// the results came from.
func (r *Results) WriteStats(w io.Writer, env []string) error {
	var sb strings.Builder
	sb.WriteString("# Benchmark results\n\n")
	sb.WriteString("Medians of every run, on one thread. Written by `bench-docker.sh`; see README.md.\n")
	if len(env) > 0 {
		sb.WriteString("\n## Environment\n\n")
		for _, e := range env {
			fmt.Fprintf(&sb, "- %s\n", e)
		}
	}

	if corpus := r.res["Corpus"][""]; corpus != nil {
		sb.WriteString("\n## Real forum posts\n\n")
		sb.WriteString("The 8,000 anonymized forum posts in sample/anonymized.jsonl, rendered to HTML. Memory is only " +
			"measured in Go.\n\n")
		sb.WriteString("| Library | Posts per second | MB per second | Memory | Allocations |\n")
		sb.WriteString("|---|--:|--:|--:|--:|\n")
		for _, b := range bars(corpus, r.libs, "posts/s", true) {
			res := corpus[b.name]
			fmt.Fprintf(&sb, "| %s | %s | %s | %s | %s |\n", b.name, formatSI(b.value, ""),
				number(res.median("MB/s"), 1), optional(res.median("B/op"), formatBytes),
				optional(res.median("allocs/op"), func(v float64) string { return formatSI(v, "") }))
		}
	}

	table := func(title, about string, group map[string]map[string]result) {
		if group == nil {
			return
		}
		var cases []string
		for _, c := range r.cases {
			if group[c] != nil {
				cases = append(cases, c)
			}
		}
		// Libraries are ordered by how many times slower than the fastest they are for each kind of post, on average
		// (the geometric mean), so that a library without results for some kinds isn't ranked higher for it.
		best := map[string]float64{}
		for _, c := range cases {
			for _, res := range group[c] {
				best[c] = max(best[c], res.median("posts/s"))
			}
		}
		var libs []string
		logs := map[string]float64{}
		n := map[string]int{}
		for _, lib := range r.libs {
			for _, c := range cases {
				if res, ok := group[c][lib]; ok {
					if !slices.Contains(libs, lib) {
						libs = append(libs, lib)
					}
					logs[lib] += math.Log(best[c] / res.median("posts/s"))
					n[lib]++
				}
			}
		}
		slowness := func(lib string) float64 {
			return logs[lib] / float64(n[lib])
		}
		slices.SortStableFunc(libs, func(a, b string) int {
			switch {
			case slowness(a) < slowness(b):
				return -1
			case slowness(a) > slowness(b):
				return 1
			}
			return 0
		})
		fmt.Fprintf(&sb, "\n## %s\n\n%s\n\n| Library | %s |\n|---|%s\n", title, about, strings.Join(cases, " | "),
			strings.Repeat("--:|", len(cases)))
		for _, lib := range libs {
			fmt.Fprintf(&sb, "| %s |", lib)
			for _, c := range cases {
				v := math.NaN()
				if res, ok := group[c][lib]; ok {
					v = res.median("posts/s")
				}
				fmt.Fprintf(&sb, " %s |", optional(v, func(v float64) string { return formatSI(v, "") }))
			}
			sb.WriteString("\n")
		}
	}
	table("Posts rendered to HTML", "Posts per second, for each kind of post in posts/posts.go. A library has no "+
		"result for the kinds that it can't render, which posts.Unsupported lists.", r.res["Compare"])
	table("Posts parsed into a tree", "Posts per second, for libraries that can parse without rendering.",
		r.res["Parse"])

	_, err := io.WriteString(w, sb.String())
	return err
}

func number(v float64, digits int) string {
	if math.IsNaN(v) {
		return "–"
	}
	return fmt.Sprintf("%.*f", digits, v)
}

func optional(v float64, format func(float64) string) string {
	if math.IsNaN(v) {
		return "–"
	}
	return format(v)
}
