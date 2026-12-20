# bbcode-benchmarks

Benchmarks for BBCode engines in various languages.

Each engine is benchmarked using 9 kinds of posts and a corpus of 8,000 real forum posts (anonymized).

If you have a forum and would like to help improve the benchmark, please consider opening a PR with an anonymized sample
of posts from your forum.

The real forum posts had their words anonymized by replacing them with words from a
[Wikipedia article](https://en.wikipedia.org/wiki/Never_Gonna_Give_You_Up), and URLs and IDs got the same treatment.
The tags usage, grammar, word counts, and anything else that matters in such a benchmark were preserved.

Just so you know, although I checked and edited it, everything past this point was written by an LLM.

## Results

![Real forum posts rendered to HTML per second, for each library](charts/corpus-speed.svg)

![A typical post rendered to HTML, posts per second, for each library](charts/typical-speed.svg)

[results.md](results.md) has every figure, with the machine and the versions they came from. There are also charts of
[each kind of post](charts/posts-speed.svg), [parsing without rendering](charts/parse-speed.svg) and
[memory use in Go](charts/corpus-memory.svg).

The libraries support different tags and differ in what they escape, so the fastest one isn't always doing the same
work as the others. See [Fairness](#fairness) and [Libraries](#libraries) before comparing two of them.

## Running

Everything runs in Docker, so the only thing needed is Docker with BuildKit, which is its default builder:

```sh
./bench-docker.sh
```

It builds every library and benchmark in an image, at the same time, each in its own stage of the `Dockerfile`. Then it
runs the benchmarks one after another, in ten rounds that each run every benchmark once, and writes these into this
directory:

- `results-go.txt` and `results-other.txt`: every result, in Go's benchmark format;
- `results.md`: a summary, with the machine and the version of every tool and library;
- `charts/`: the charts, which follow the reader's light or dark mode. `posts-speed.svg` only shows the ten fastest
  libraries for each kind of post; `results.md` has them all.

A full run takes about 45 minutes. Results are the median of the rounds, and running in rounds means that anything else
the machine does slows every library down a little, rather than one library a lot.

Arguments go to `cmd/bench`, which runs the benchmarks in the image: `-count 1 -benchtime 100ms` makes a quick run, and
`-outputs` prints what each library makes of each kind of post instead. `-only` runs some of the benchmarks and keeps
the other results, as `-only bench-php` does for PHP and `-only bench-js` for JavaScript.

`bench-full.sh` does a full run and also keeps its output in `bench.log`.

To redraw the charts and the summary from the results without running anything again, as after changing how they look:

```sh
cat results-go.txt results-other.txt | go run ./cmd/charts
```

Everything is pinned: the Go, Rust, PHP and Node.js images by digest, which also pins the C and C++ compilers in them
(GCC 14.2 on Debian 13), the Go, Rust, PHP and JavaScript libraries by `go.sum`, `Cargo.lock`, `composer.lock` and
`package-lock.json`, the nightly Rust that BBClash needs by `harness/rust/nightly/rust-toolchain.toml`, and the C and
C++ libraries, Discourse and Epochtalk by commit, in the `Dockerfile`.

Each language has a harness that times libraries the way Go's benchmarks do, on one thread, and prints results in Go's
format. Results from different languages compare fairly for speed, but not for memory, which is only measured in Go.

Gosora's BBCode engine can't be imported from Gosora, so `gosora/` has a copy of it, separated from the rest of Gosora.
It is copyright Azareal and licensed under the GPL, version 3: see `gosora/LICENSE`. The changes made to it are listed
at the top of `gosora/bbcode.go`.

## Fairness

Every library is given the best conditions it can have:

- Each library's state, such as a parser, its tags or its compiled regular expressions, is made once and reused for
  every post, where its API allows that. lucid-bbcode, moechat/parser and dracory/base/bbcode set themselves up again
  on every call, and offer no way not to, so that is part of their time. usips/bbcode-rs's `parse()` does the same,
  but it also offers a parser and a renderer to keep, so those are used.
- bbcodelib keeps every tag it has parsed, so it gets slower with every post. Its harness clears that list after each
  post, which made it about 40% faster on the forum posts, with identical output.
- C and C++ are built with `-O3 -march=native -flto`, which was faster than `-O2` for both C and C++ libraries, though
  only by a few percent. Rust is built with link-time optimization, a single codegen unit and `target-cpu=native`, and
  Go with the newest `GOAMD64` level the CPU supports. The image is built on the machine that runs it, so native code
  is safe.
- bbscope is built with its `perf` feature, which makes its regular expressions faster.
- The Go benchmarks run with `GOGC=400`, so the garbage collector runs a quarter as often. Every Go library was faster
  for it, those that allocate the most by up to 35%; higher settings made little difference.
- Where the linker puts a function can change its speed: one fast-bbcode benchmark differed by about 20% between
  builds whose hot functions had identical machine code. So the Go benchmarks are linked ten times, with their functions
  in a different order each time (`-randlayout`, with fixed seeds), and each round uses the next of these. All the Go
  libraries are in the same binary, so this applies to each of them. Use at least ten rounds, the default, to get all
  ten layouts. The other languages' benchmarks have a single layout.
- Libraries in C and C++ may return memory they keep, rather than a copy for each post.
- PHP runs with OPcache and its tracing JIT, which is off by default. It made every PHP library faster, by up to 1.9
  times, except chriskonnertz/bbcode, which it made no difference to. Each library is set up once and stays warm, while
  a PHP web page sets it up again for each request, so this is the best that each can do.
- s9e/text-formatter has only the tags that these posts need, and its fastest renderer. Sites that use it, such as phpBB
  and Flarum, keep the parsed form of each post and only render it on each view, which is quicker than the parsing and
  rendering timed here.
- Decoda's strict mode is off, since it rejects attributes without quotes, such as those in `[url=…]`.
- JavaScript runs in Node.js with its default settings. A larger heap for new objects, which is what helps Go, made no
  difference to any library.
- V8 can return a string that is still in pieces, and only joins them when something reads it. The harness reads one
  character of each result, so that this is timed, as it is for the other languages. It cost at most about 14%.
- Discourse's server sets its engine up again for every post, but the preview in its editor keeps one, so the harness
  does too. It has Discourse's default settings and no plugins other than one for colors. Looking up users, topics and
  uploads, for which Discourse asks its database, finds nothing at once.
- The Go libraries return a new string for each post. Where one can write to a reused buffer instead, as fast-bbcode and
  vimagination/bbcode can, its benchmark still copies the result into a string.

## Libraries

| Library | Language | Approach | Escapes HTML | Allows `javascript:` links |
|---|---|---|---|---|
| [Azareal/Gosora](https://github.com/Azareal/Gosora) | Go | byte scanner and regular expressions | yes, before parsing | no |
| [dracory/base/bbcode](https://pkg.go.dev/github.com/dracory/base/bbcode) | Go | regular expressions | **no** | yes |
| [fast-bbcode](https://github.com/termermc/go-fast-bbcode) | Go | parser | yes | no |
| [frustra/bbcode](https://github.com/frustra/bbcode) | Go | parser | yes | yes |
| [KitlerUA/bbparser](https://github.com/KitlerUA/bbparser) | Go | string search | yes | yes |
| [moechat/parser](https://github.com/moechat/parser) | Go | regular expressions | yes | no |
| [msg7086/lucid-bbcode](https://github.com/msg7086/lucid-bbcode) | Go | parser | yes | no |
| [namreg/bbgo](https://github.com/namreg/bbgo) | Go | parser | yes | yes |
| [vimagination.zapto.org/bbcode](https://pkg.go.dev/vimagination.zapto.org/bbcode) | Go | parser | yes | yes |
| [PECL bbcode](https://github.com/esminis/php_pecl_bbcode) | C | parser | yes, before parsing, as PHP does | yes |
| [bbcodelib](https://github.com/milahu/bbcodelib) | C++ | lexer and parser | **no** | no |
| [BBClash](https://github.com/Deadman0451/BBClash) | Rust | parser | yes, but without the `;` that ends each entity | no |
| [bbscope](https://github.com/randomouscrap98/bbscope-rust) | Rust | regular expressions | yes | yes |
| [usips/bbcode-rs](https://github.com/usips/bbcode-rs) | Rust | parser | yes | no |
| [chriskonnertz/bbcode](https://github.com/chriskonnertz/bbcode) | PHP | character scanner | yes | yes |
| [genert/bbcode](https://github.com/Genert/bbcode) | PHP | regular expressions | **no** | yes |
| [golonka/bbcodeparser](https://github.com/juiceland/BBCodeParser) | PHP | regular expressions | **no** | yes |
| [jbbcode/jbbcode](https://github.com/jbowens/jBBCode) | PHP | parser | **no** | no |
| [mjohnson/decoda](https://github.com/milesj/decoda) | PHP | lexer and parser | yes | no |
| [s9e/text-formatter](https://github.com/s9e/TextFormatter) | PHP | parser | yes | no |
| [thunderer/shortcode](https://github.com/thunderer/Shortcode) | PHP | parser | yes, before parsing | yes, its users' handlers decide |
| [vanilla/nbbc](https://github.com/vanilla/nbbc) | PHP | lexer and parser | yes | no |
| [bbcode](https://github.com/ncb000gt/node-bbcode) | JavaScript | one regular expression and a tag stack | yes, before parsing | no |
| [bbcode-compiler](https://github.com/Trinovantes/bbcode-compiler) | JavaScript | lexer and parser | yes | no |
| [bbcode-parser](https://github.com/svenslaggare/BBCodeParser) | JavaScript | parser | yes | no |
| [bbcodejs](https://github.com/vishnevskiy/bbcodejs) | JavaScript | parser | yes | no |
| [@bbob/html](https://github.com/JiLiZART/BBob) | JavaScript | lexer and parser | **no** | no |
| [bulletin-board-code](https://github.com/tada5hi/bulletin-board-code) | JavaScript | parser | yes | no |
| [Discourse](https://github.com/discourse/discourse/tree/main/frontend/discourse-markdown-it) | JavaScript | Markdown parser with BBCode rules, then an HTML sanitizer | no, it allows safe HTML | no |
| [Epochtalk](https://github.com/epochtalk/epochtalk/tree/master/modules/ept-bbcode-parser) | JavaScript | regular expressions | yes | no |
| [js-bbcode-parser](https://github.com/DasRed/js-bbcode-parser) | JavaScript | regular expressions | yes | no |
| [nbbcjs](https://github.com/QuestionCove/nbbcjs) | JavaScript | lexer and parser | yes | no |
| [xbbcode-parser](https://github.com/patorjk/Extendible-BBCode-Parser) | JavaScript | regular expressions | yes | no |
| [ya-bbcode](https://github.com/nodecraft/ya-bbcode) | JavaScript | parser | yes | no |

These only parse, so they are in the parse benchmark:

| Library | Language |
|---|---|
| [legendary-code/bbcode](https://github.com/legendary-code/bbcode) | Go |
| [bbcpp](https://github.com/zethon/bbcpp) | C++ |
| [bbcode-tagger](https://github.com/arviceblot/bbcode-tagger) | Rust |

The C library, s9e/text-formatter and thunderer/shortcode leave the tags to their users, so their harnesses define tags
like the other libraries' defaults. PHP sites escape posts with `htmlspecialchars()` before handing them to the C
library, so its harness does too, as do Gosora's, thunderer/shortcode's and the JavaScript library bbcode's. The
escaping is timed.

Discourse and Epochtalk are forums written in JavaScript, or partly so, with BBCode parsers of their own:

- Discourse renders Markdown, HTML and BBCode together, on its server as well as in the browser, so it does much more
  for each post than a BBCode library. It is bundled here by Discourse's own build script.
- Epochtalk's parser is an extended version of xbbcode-parser. The one here is from Epochtalk's repository, which is
  newer than `epochtalk-bbcode-parser` on npm.
- NodeBB, the most popular JavaScript forum, uses Markdown and has no BBCode parser. Its plugin
  nodebb-plugin-bbcode-parser uses bbcode-parser, which is here.

Left out:

- [CalebQ42/bbConvert](https://github.com/CalebQ42/bbConvert) (Go) panics with an index out of range in its generated
  regular expression code on every `[url]` and `[img]` tag, in every release up to v1.0.7, its latest commit.
- Forks of frustra/bbcode (luispater, naokij, handmadenetwork, skiy, Snawoot), which would measure the same code.
- [prgra/bbcode](https://github.com/prgra/bbcode) and [sirclo-solution/bbcode](https://github.com/sirclo-solution/bbcode)
  (Go), which don't render HTML through a comparable API.
- [yendefrr/bbmd](https://github.com/yendefrr/bbmd) and [WoozyMasta/steammark](https://github.com/WoozyMasta/steammark)
  (Go), which turn BBCode into Markdown, not HTML.
- [bbcode](https://github.com/ChrisMacNaughton/bbcode-rs) (Rust), which swaps the address and the text of
  `[url=…]` links and doesn't escape HTML, and [bbx](https://github.com/moonheart08/bbx) (Rust), which closes tags it
  never opened and leaves stray tag names in its output.
- [ivartj/bbcode](https://github.com/ivartj/bbcode) (C), which its author calls unfinished,
  [osu-bbcode](https://github.com/424ever/osu-bbcode) (C), which renders osu!'s own BBCode, and
  [bbcode-compiler](https://github.com/nathanpc/bbcode-compiler) (C), which is a set of command line tools.
- [nodebb-plugin-bbcodes](https://github.com/APXEOLOG/nodebb-plugin-bbcodes) (JavaScript), a NodeBB plugin from 2015
  that turns `[url]…[/url]` into a link to "undefined", with that as its text.
- [bbcode-to-html](https://github.com/ThomasPapp/bbcode-to-html) (JavaScript), which throws an exception for any tag it
  doesn't know, including `[quote]` and `[code]`, and ts-bbcode-parser (JavaScript), which is much like an old
  js-bbcode-parser.
- [SCEditor](https://github.com/samclarke/SCEditor) and [WysiBB](https://github.com/jordandelozier/wysibb) (JavaScript),
  which are editors that need a browser, and bbcode-to-react and @bbob/react, which make React elements, not HTML.

### Tags added to libraries

Some libraries have no `[quote=…]` or `[color=…]` by default. Leaving those as text is less work than rendering them, so
the harnesses add them in whatever way the library offers its users:

| Library | Added | With |
|---|---|---|
| KitlerUA/bbparser | quotes | its `Handlers` map |
| moechat/parser | quotes | `AddBbToken` |
| msg7086/lucid-bbcode | colors | `WithTag` |
| bbscope | colors | additional matchers |
| genert/bbcode | colors, and quotes with an author | `addParser` |
| golonka/bbcodeparser | colors with names, as it only has hexadecimal ones | `setParser` |
| jbbcode/jbbcode | quotes | `addBBCode` |
| Discourse | colors | a Markdown feature, as its plugins do |
| js-bbcode-parser | quotes | codes given to its constructor |
| ya-bbcode | colors | `registerTag` |

### Posts that some libraries can't render

A library that leaves a post's tags as text has less to do than the others, so its result for that post isn't reported.
The harnesses still run it, and `./bench-docker.sh -outputs` shows what it makes of the post. `Unsupported` in
`posts/posts.go` lists these:

| Library | Not reported | Why |
|---|---|---|
| Azareal/Gosora | nested quotes, typical, code, list, rainbow | Its tags are fixed, with no quotes with an author, lists or colors, and its `[code]` needs a new line. |
| dracory/base/bbcode | nested quotes | Its tags are fixed, with no quotes with an author. |
| frustra/bbcode, moechat/parser | list | They have no lists. |
| KitlerUA/bbparser | code | Its `[code]` needs a new line. |
| jbbcode/jbbcode | code, list | It has neither. |
| Discourse | nested quotes, list | Each quote has to start on its own line, and it has no lists as BBCode. |
| js-bbcode-parser | list | It needs a `[/*]` after each list item. |
| bbcode-parser | nested quotes, typical, list, article, rainbow | It only recognizes options in quotes, as in `[color="red"]`, and has no quotes, lists, colors or sizes. |
| bbcode-compiler | nested quotes | It only renders the outermost quote. |

The `typical` and `article` posts have many tags, so a library is only left out of them if it renders few of those. Some
that are reported leave one of them as text: in `typical`, dracory/base/bbcode the quote, and frustra/bbcode,
moechat/parser, jbbcode/jbbcode and Discourse the list; in `article`, many libraries the sizes, and thunderer/shortcode
the link. Every library renders the real forum posts.

The table of results orders libraries by how many times slower than the fastest they are for each kind of post, on
average, so that leaving a post out doesn't rank a library higher.

## Adding a library

1. Add it to its language's harness in `harness/`: `go/bench_test.go`, `rust/stable/src/main.rs`, `php/contenders.php`
   or `js/contenders.mjs`. PHP and JavaScript libraries also go in the list in `php/bench-php` or `js/bench-js`. C and
   C++ libraries each have a program of their own, which uses `harness/bench.h`, a stage in the `Dockerfile`, and an
   entry in `harnesses` in `cmd/bench/main.go`.
2. Pin its version, in its language's lock file or by commit in the `Dockerfile`.
3. Set it up once and reuse that for every post, if its API allows that, and use its fastest documented settings.
4. Check what it makes of each kind of post with `./bench-docker.sh -outputs`.
5. If it has no quotes or colors, add them in the way that it offers its users, if there is one.
6. If it still leaves a post's tags as text, add the post to its entry in `Unsupported` in `posts/posts.go`.
7. Add it to the tables above, with anything that makes its results less comparable.

A library in another language needs a harness that takes the arguments described in `harness/bench.h` and prints results
in Go's format.
