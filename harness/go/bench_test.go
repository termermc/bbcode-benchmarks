// Package benchmarks benchmarks the Go libraries. Those in other languages are benchmarked by the harnesses in the
// directories beside this one, which render the same posts.
package benchmarks

import (
	"bytes"
	"html"
	"os"
	"path/filepath"
	"testing"

	kitlerua "github.com/KitlerUA/bbparser"
	dracory "github.com/dracory/base/bbcode"
	frustra "github.com/frustra/bbcode"
	legendary "github.com/legendary-code/bbcode"
	moechat "github.com/moechat/parser/bbcode"
	lucid "github.com/msg7086/lucid-bbcode"
	"github.com/namreg/bbgo"
	gosora "github.com/termermc/bbcode-benchmarks/gosora"
	"github.com/termermc/bbcode-benchmarks/posts"
	fast "pkg.termer.net/fast-bbcode"
	vimagination "vimagination.zapto.org/bbcode"
	"vimagination.zapto.org/bbcode/bbcodehtml"
)

// contender renders BBCode to HTML. Each one is made once per benchmark, so that libraries which can reuse state
// between documents get to do so.
type contender struct {
	// The library's name and language. Go writes each space in it as "_" in the results, as the other harnesses do.
	name string

	// Whether it parses into a tree, rather than rewriting the source with regular expressions or string searches.
	parser bool

	make func() func(src string) string
}

// fastTags are the tags that fast-bbcode parses: all that it supports.
var fastTags = fast.MustTagSet(fast.AllTags()...)

var contenders = []contender{
	// Gosora escapes posts as they are saved and runs its BBCode engine on the escaped text, so the escaping is timed
	// here too.
	{"Azareal/Gosora (Go)", false, func() func(string) string {
		if err := gosora.InitBbcode(); err != nil {
			panic(err)
		}
		return func(src string) string {
			return gosora.BbcodeFullParse(html.EscapeString(src))
		}
	}},
	{"dracory/base/bbcode (Go)", false, func() func(string) string {
		return dracory.BbcodeToHtml
	}},
	{"pkg.termer.net/fast-bbcode (Go)", true, func() func(string) string {
		p := fast.NewParser()
		r := fast.NewRenderer(fast.Config{Handlers: fast.HTMLHandlers()})
		var buf []byte
		return func(src string) string {
			p.Reset()
			buf = r.Append(buf[:0], p.Parse(src, fastTags))
			return string(buf)
		}
	}},
	{"frustra/bbcode (Go)", true, func() func(string) string {
		c := frustra.NewCompiler(true, true)
		return c.Compile
	}},
	// It has no quotes, so this adds them.
	{"KitlerUA/bbparser (Go)", false, func() func(string) string {
		p := kitlerua.NewDefault()
		p.Handlers["quote"] = func(tag kitlerua.Tag, content string) string {
			// This is the key it uses for the option in [tag=option]. It has escaped the post by now.
			if author := tag.Attributes["starting"]; author != "" {
				return "<blockquote><cite>" + author + " said:</cite>" + content + "</blockquote>"
			}
			return "<blockquote>" + content + "</blockquote>"
		}
		return p.Parse
	}},
	// It has no quotes, so this adds them.
	{"moechat/parser (Go)", false, func() func(string) string {
		moechat.AddBbToken("quote", moechat.HtmlTags{
			// It closes these itself.
			Tags: []string{"blockquote"},
			// The first argument is the option. It has escaped the post by now.
			OutputFunc: func(args []string) string {
				if args[0] == "" {
					return "<blockquote>"
				}
				return "<blockquote><cite>" + args[0] + " said:</cite>"
			},
		})
		return func(src string) string {
			out, _ := moechat.Parse(src)
			return out
		}
	}},
	// It has no colors, so this adds them. It can only put an option in an attribute as it is, which suits <font>.
	{"msg7086/lucid-bbcode (Go)", true, func() func(string) string {
		color := lucid.WithTag(lucid.TagDefinition{Name: "color", HTMLTag: "font", Attributes: []string{"color"}})
		return func(src string) string { return lucid.Render(src, color) }
	}},
	{"namreg/bbgo (Go)", true, func() func(string) string {
		return bbgo.New().Parse
	}},
	{"vimagination/bbcode (Go)", true, func() func(string) string {
		b := vimagination.New(bbcodehtml.All...)
		var buf bytes.Buffer
		return func(src string) string {
			buf.Reset()
			b.ConvertString(&buf, src)
			return buf.String()
		}
	}},
}

// BenchmarkCompare measures how many posts of each kind each library can render to HTML per second on one thread. Run
// it with:
//
//	go test -run '^$' -bench Compare -cpu 1 ./harness/go
func BenchmarkCompare(b *testing.B) {
	for _, post := range posts.Kinds {
		for _, c := range contenders {
			b.Run(post.Name+"/"+c.name, func(b *testing.B) {
				benchPost(b, post.Src, c.make())
			})
		}
	}
}

// BenchmarkParse compares libraries that can parse BBCode into a tree without rendering it.
func BenchmarkParse(b *testing.B) {
	for _, post := range posts.Kinds {
		b.Run(post.Name+"/pkg.termer.net/fast-bbcode (Go)", func(b *testing.B) {
			p := fast.NewParser()
			benchPost(b, post.Src, func(src string) string {
				p.Reset()
				p.Parse(src, fastTags)
				return ""
			})
		})
		b.Run(post.Name+"/legendary-code/bbcode (Go)", func(b *testing.B) {
			benchPost(b, post.Src, func(src string) string {
				legendary.ParseString(src)
				return ""
			})
		})
	}
}

// BenchmarkCorpus renders every post in sample/anonymized.jsonl: 8,000 real forum posts, anonymized as README.md
// describes.
func BenchmarkCorpus(b *testing.B) {
	corpus := loadCorpus(b)
	var size int64
	for _, src := range corpus {
		size += int64(len(src))
	}
	for _, c := range contenders {
		b.Run(c.name, func(b *testing.B) {
			render := c.make()
			b.ReportAllocs()
			b.SetBytes(size)
			for b.Loop() {
				for _, src := range corpus {
					render(src)
				}
			}
			b.ReportMetric(float64(b.N)*float64(len(corpus))/b.Elapsed().Seconds(), "posts/s")
		})
	}
}

func loadCorpus(b *testing.B) []string {
	// cmd/bench runs this where the posts are, but "go test" runs it in this directory.
	path := posts.CorpusPath
	if _, err := os.Stat(path); err != nil {
		path = filepath.Join("..", "..", path)
	}
	corpus, err := posts.LoadCorpus(path)
	if err != nil {
		b.Fatal(err)
	}
	return corpus
}

func benchPost(b *testing.B, src string, render func(string) string) {
	b.ReportAllocs()
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		render(src)
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "posts/s")
}

// TestOutputs prints what each library makes of each post, to check that they all do comparable work. Run it with -v.
func TestOutputs(t *testing.T) {
	for _, post := range posts.Kinds {
		for _, c := range contenders {
			out := c.make()(post.Src)
			if len(out) > 300 {
				out = out[:300] + "…"
			}
			t.Logf("%s / %s:\n%s\n", post.Name, c.name, out)
		}
	}
}
