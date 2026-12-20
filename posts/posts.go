// Package posts holds the posts that every benchmark renders, in every language.
package posts

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Post is one post to render.
type Post struct {
	Name string
	Src  string
}

// CorpusPath is the anonymized sample of real forum posts, relative to the repository root. README.md
// describes how it was made.
const CorpusPath = "sample/anonymized.jsonl"

const sentence = "The quick brown fox jumps over the lazy dog, then stops to think about what it has done and why. "

// Kinds are made-up posts of the kinds that forums have, limited to tags that most libraries support. Spaces in their
// names are written as "_", as in the results.
var Kinds = []Post{
	{"one-liner", "lol same, thanks for posting"},
	{"plain", strings.TrimSpace(strings.Repeat(sentence, 3))},
	{"reply", "[b]Bob[/b] I agree, [b]this[/b] is the way to go: [url]https://example.com/thread/123[/url]"},
	{"nested_quotes", `[quote=Al][quote=Bo][quote=Cy]` + strings.Repeat(sentence+"[/quote]", 3) + "\nAgreed."},
	{"typical", `[quote=Bob]I think [b]this[/b] is [i]great[/i].[/quote]
Hey alice, have a look at [url=https://example.com/a?b=c]this page[/url]!
It's a fairly ordinary comment with a few sentences of plain text in it, array[0] included.
[list]
[*]First point
[*]Second [color=red]point[/color]
[/list]
[code]if a[b] { return }[/code]
`},
	{"code", "Try this:\n[code]\n" + strings.Repeat("\tx[i] = y[i+1] // shift down\n", 40) +
		"[/code]\nDoes that work?"},
	{"list", list()},
	{"article", article()},
	{"rainbow", strings.Repeat("[color=red]a[/color][color=blue]b[/color]", 100)},
}

// Unsupported are the kinds of post that each library can't render, by the library's name in the results with
// spaces: those whose main tags it leaves as text, or, for the posts with many tags, most of whose tags it does. Its
// results for them aren't reported, since it would be timed doing less work than the others. Run the benchmarks with
// -outputs to see what each library makes of each post.
var Unsupported = map[string][]string{
	// Its tags are fixed, and have no quotes with an author, lists or colors, and its [code] needs a new line.
	"Azareal/Gosora (Go)": {"nested quotes", "typical", "code", "list", "rainbow"},
	// Its tags are fixed, and have no quotes with an author.
	"dracory/base/bbcode (Go)": {"nested quotes"},
	"frustra/bbcode (Go)":      {"list"},
	"moechat/parser (Go)":      {"list"},
	// Its [code] needs a new line.
	"KitlerUA/bbparser (Go)": {"code"},
	"jbbcode/jbbcode (PHP)":  {"code", "list"},
	// Each quote has to start on its own line, so it only renders the outermost.
	"Discourse (JS)": {"nested quotes", "list"},
	// It needs a [/*] after each list item.
	"js-bbcode-parser (JS)": {"list"},
	// It only recognizes options in quotes, as in [color="red"], and has no quotes, lists, colors or sizes.
	"bbcode-parser (JS)": {"nested quotes", "typical", "list", "article", "rainbow"},
	// It only renders the outermost quote.
	"bbcode-compiler (JS)": {"nested quotes"},
}

func list() string {
	var sb strings.Builder
	sb.WriteString("My favourites:\n[list]\n")
	for i := range 15 {
		fmt.Fprintf(&sb, "[*][b]Item %d[/b]: some words about why it is on the list\n", i)
	}
	sb.WriteString("[/list]")
	return sb.String()
}

func article() string {
	section := "[size=5]Section[/size]\n" + strings.Repeat(sentence, 6) +
		"\n\n[b]Note:[/b] see [url=https://example.com/page]this page[/url] and [i]that[/i] one.\n" +
		strings.Repeat(sentence, 5) + "\n[img]https://example.com/a.png[/img]\n"
	return strings.Repeat(section, 8)
}

// LoadCorpus reads a file of posts, written one JSON string per line.
func LoadCorpus(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var corpus []string
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		var post string
		if err := json.Unmarshal(sc.Bytes(), &post); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		corpus = append(corpus, post)
	}
	return corpus, sc.Err()
}

// WriteFile writes posts in a format that is easy to read without a JSON library, for the harnesses in other
// languages: each post's name, a newline, its length in bytes, a newline, the post and a newline.
func WriteFile(path string, ps []Post) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, p := range ps {
		fmt.Fprintf(w, "%s\n%d\n%s\n", p.Name, len(p.Src), p.Src)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
