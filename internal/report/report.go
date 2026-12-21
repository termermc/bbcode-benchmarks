// Package report turns benchmark results in Go's format into SVG bar charts and a Markdown summary. It reads the
// results of the Go benchmarks and of the harnesses for other languages, which all write "_" for each space in the
// name of a library or a kind of post.
//
// Every figure is the median of the runs.
package report

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Results are parsed benchmark results.
type Results struct {
	res   results
	libs  []string
	cases []string
}

// Parse reads benchmark results in Go's format. Other lines are ignored.
func Parse(r io.Reader) (*Results, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	res, libs, cases, err := parse(sc)
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("no benchmark results")
	}
	return &Results{res, libs, cases}, nil
}

// Exclude removes the results of the libraries for the kinds of post that they can't render, which are given by
// library.
func (r *Results) Exclude(unsupported map[string][]string) {
	for lib, cases := range unsupported {
		for _, c := range cases {
			for _, group := range r.res {
				delete(group[c], lib)
			}
		}
	}
}

// WriteCharts writes the charts into dir, returning their paths.
func (r *Results) WriteCharts(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var paths []string
	write := func(name, svg string) error {
		path := filepath.Join(dir, name)
		paths = append(paths, path)
		return os.WriteFile(path, []byte(svg), 0o644)
	}
	res, libs, cases := r.res, r.libs, r.cases
	var charts []func() error
	if corpus := res["Corpus"][""]; corpus != nil {
		charts = append(charts, func() error {
			return write("corpus-speed.svg", barChart("Real forum posts rendered to HTML per second",
				"One thread, higher is better", corpus, libs, "posts/s", formatRate, true))
		}, func() error {
			return write("corpus-memory.svg", barChart("Memory allocated to render the same posts",
				"Go libraries only, lower is better", corpus, libs, "B/op", formatBytes, false))
		})
	}
	if typical := res["Compare"]["typical"]; typical != nil {
		charts = append(charts, func() error {
			return write("typical-speed.svg", barChart("A typical post rendered to HTML, posts per second",
				"One thread, higher is better", typical, libs, "posts/s", formatRate, true))
		})
	}
	if cmp := res["Compare"]; cmp != nil {
		charts = append(charts, func() error {
			return write("posts-speed.svg", smallMultiples("Posts rendered to HTML per second, by kind of post",
				"One thread, higher is better", cmp, cases, libs))
		})
	}
	if p := res["Parse"]; p != nil {
		charts = append(charts, func() error {
			return write("parse-speed.svg", smallMultiples("Posts parsed into a tree per second, by kind of post",
				"One thread, higher is better", p, cases, nil))
		})
	}
	for _, c := range charts {
		if err := c(); err != nil {
			return paths, err
		}
	}
	return paths, nil
}

// maxPanelBars is how many libraries each panel of a chart with many panels shows, so that it isn't too tall to read.
// The summary has the rest.
const maxPanelBars = 10

// result holds every run of one benchmark, by metric unit.
type result map[string][]float64

func (r result) median(unit string) float64 {
	v := slices.Clone(r[unit])
	if len(v) == 0 {
		return math.NaN()
	}
	slices.Sort(v)
	if len(v)%2 == 1 {
		return v[len(v)/2]
	}
	return (v[len(v)/2-1] + v[len(v)/2]) / 2
}

// results are keyed by group ("Compare", "Parse" or "Corpus"), then case ("typical", or "" for Corpus), then library.
type results map[string]map[string]map[string]result

// parse reads benchmark lines such as
//
//	BenchmarkCompare/typical/frustra/bbcode  1000  1234 ns/op  56.7 MB/s  810373 posts/s  1234 B/op  12 allocs/op
//
// returning the results, plus library and case names in the order they first appear.
func parse(sc *bufio.Scanner) (res results, libs, cases []string, err error) {
	res = results{}
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 4 || !strings.HasPrefix(f[0], "Benchmark") {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(f[0], "Benchmark"), "/")
		group, rest := parts[0], parts[1:]
		var c string
		if group != "Corpus" {
			if len(rest) < 2 {
				continue
			}
			c, rest = strings.ReplaceAll(rest[0], "_", " "), rest[1:]
		}
		lib := strings.Join(rest, "/")
		if i := strings.LastIndexByte(lib, '-'); i >= 0 {
			if _, err := strconv.Atoi(lib[i+1:]); err == nil {
				lib = lib[:i] // GOMAXPROCS suffix
			}
		}
		lib = strings.ReplaceAll(lib, "_", " ")
		if res[group] == nil {
			res[group] = map[string]map[string]result{}
		}
		if res[group][c] == nil {
			res[group][c] = map[string]result{}
			if c != "" && !slices.Contains(cases, c) {
				cases = append(cases, c)
			}
		}
		r := res[group][c][lib]
		if r == nil {
			r = result{}
			res[group][c][lib] = r
			if !slices.Contains(libs, lib) {
				libs = append(libs, lib)
			}
		}
		// f[1] is the iteration count; then come value-unit pairs.
		for i := 2; i+1 < len(f); i += 2 {
			if v, err := strconv.ParseFloat(f[i], 64); err == nil {
				r[f[i+1]] = append(r[f[i+1]], v)
			}
		}
	}
	return res, libs, cases, sc.Err()
}

type bar struct {
	name  string
	value float64
}

// bars returns the median of unit for each library in rs, best first.
func bars(rs map[string]result, libs []string, unit string, higherIsBetter bool) []bar {
	var bs []bar
	for _, lib := range libs {
		if r, ok := rs[lib]; ok {
			if v := r.median(unit); !math.IsNaN(v) {
				bs = append(bs, bar{lib, v})
			}
		}
	}
	slices.SortFunc(bs, func(a, b bar) int {
		if higherIsBetter {
			a, b = b, a
		}
		switch {
		case a.value < b.value:
			return -1
		case a.value > b.value:
			return 1
		}
		return 0
	})
	return bs
}

const (
	width      = 760
	labelWidth = 210
	valueWidth = 130
	rowHeight  = 26
	barHeight  = 16
	headHeight = 58
	plotWidth  = width - labelWidth - valueWidth
)

// style works in light and dark pages: GitHub shows README images in an <img>, where prefers-color-scheme applies.
const style = `<style>
.surface{fill:#ffffff}.title{fill:#191919;font:600 15px sans-serif}.sub,.label,.value{fill:#666666;font:12px sans-serif}
.bar{fill:#257de0}.grid{stroke:#e6e6e6}
.panel{fill:#191919;font:600 13px sans-serif}
@media (prefers-color-scheme:dark){.surface{fill:#191919}.title,.panel{fill:#efefef}
.sub,.label,.value{fill:#9c9c9c}.bar{fill:#338ced}.grid{stroke:#333333}}
</style>`

func svgOpen(sb *strings.Builder, height int, title, subtitle string) {
	fmt.Fprintf(sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img">`,
		width, height, width, height)
	fmt.Fprintf(sb, "<title>%s</title>\n%s\n", html.EscapeString(title), style)
	fmt.Fprintf(sb, `<rect class="surface" width="%d" height="%d" rx="6"/>`+"\n", width, height)
	fmt.Fprintf(sb, `<text class="title" x="16" y="26">%s</text>`+"\n", html.EscapeString(title))
	fmt.Fprintf(sb, `<text class="sub" x="16" y="44">%s</text>`+"\n", html.EscapeString(subtitle))
}

// barChart draws one horizontal bar per library, best first. Every bar is labelled with its value, so no axis is
// needed.
func barChart(title, subtitle string, rs map[string]result, libs []string, unit string,
	format func(float64) string, higherIsBetter bool) string {

	bs := bars(rs, libs, unit, higherIsBetter)
	var sb strings.Builder
	height := headHeight + len(bs)*rowHeight + 12
	svgOpen(&sb, height, title, subtitle)
	drawBars(&sb, bs, headHeight, format)
	sb.WriteString("</svg>\n")
	return sb.String()
}

func drawBars(sb *strings.Builder, bs []bar, top int, format func(float64) string) {
	if len(bs) == 0 {
		return
	}
	hi := 0.0
	for _, b := range bs {
		hi = max(hi, b.value)
	}
	for i, b := range bs {
		y := top + i*rowHeight
		w := max(4, b.value/hi*plotWidth)
		fmt.Fprintf(sb, `<text class="label" x="%d" y="%d" text-anchor="end">%s</text>`+"\n",
			labelWidth-10, y+barHeight/2+4, html.EscapeString(b.name))
		fmt.Fprintf(sb, `<rect class="bar" x="%d" y="%d" width="%.1f" height="%d" rx="4"/>`+"\n",
			labelWidth, y, w, barHeight)
		fmt.Fprintf(sb, `<text class="value" x="%.1f" y="%d">%s</text>`+"\n",
			float64(labelWidth)+w+8, y+barHeight/2+4, format(b.value))
	}
}

// smallMultiples draws one panel of bars per case, each sorted best first and cut to the best maxPanelBars libraries.
func smallMultiples(title, subtitle string, rs map[string]map[string]result, cases, libs []string) string {
	if libs == nil {
		for _, c := range cases {
			for lib := range rs[c] {
				if !slices.Contains(libs, lib) {
					libs = append(libs, lib)
				}
			}
		}
		slices.Sort(libs)
	}
	type panel struct {
		name string
		bars []bar
	}
	var panels []panel
	most := 0
	for _, c := range cases {
		if bs := bars(rs[c], libs, "posts/s", true); len(bs) > 0 {
			most = max(most, len(bs))
			panels = append(panels, panel{c, bs[:min(len(bs), maxPanelBars)]})
		}
	}
	if most > maxPanelBars {
		subtitle += fmt.Sprintf(", showing the fastest %d of %d libraries for each", maxPanelBars, most)
	}
	height := headHeight
	for _, p := range panels {
		height += 24 + len(p.bars)*rowHeight + 10
	}
	var sb strings.Builder
	svgOpen(&sb, height, title, subtitle)
	y := headHeight
	for _, p := range panels {
		fmt.Fprintf(&sb, `<line class="grid" x1="16" x2="%d" y1="%d" y2="%d"/>`+"\n", width-16, y, y)
		fmt.Fprintf(&sb, `<text class="panel" x="16" y="%d">%s</text>`+"\n", y+18, html.EscapeString(p.name))
		drawBars(&sb, p.bars, y+28, formatRate)
		y += 24 + len(p.bars)*rowHeight + 10
	}
	sb.WriteString("</svg>\n")
	return sb.String()
}

func formatRate(v float64) string {
	return formatSI(v, " posts/s")
}

func formatBytes(v float64) string {
	return formatSI(v, "B")
}

func formatSI(v float64, unit string) string {
	prefixes := []string{"", "k", "M", "G", "T"}
	i := 0
	for v >= 1000 && i < len(prefixes)-1 {
		v /= 1000
		i++
	}
	digits := 0
	switch {
	case i > 0 && v < 10:
		digits = 2
	case i > 0 && v < 100:
		digits = 1
	}
	if unit == "B" {
		return strconv.FormatFloat(v, 'f', digits, 64) + " " + prefixes[i] + unit
	}
	return strconv.FormatFloat(v, 'f', digits, 64) + prefixes[i] + unit
}
