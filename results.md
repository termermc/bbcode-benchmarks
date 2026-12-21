# Benchmark results

Medians of every run, on one thread. Written by `bench-docker.sh`; see README.md.

## Environment

- CPU: Intel(R) Xeon(R) W-11855M CPU @ 3.20GHz, 12 threads
- Kernel: Linux 7.3.9-arch1-1
- Base image: Debian GNU/Linux 13 (trixie)
- C compiler: cc (Debian 14.2.0-19) 14.2.0, -O3 -march=native -flto
- PECL bbcode: esminis/php_pecl_bbcode at 00a994e0837953dcd0294ca9de3741b7a4ae66cd
- C++ compiler: c++ (Debian 14.2.0-19) 14.2.0, -O3 -march=native -flto
- bbcodelib: milahu/bbcodelib at f237f1567c15bb23e68e0ce3100d230d50343094
- bbcpp: zethon/bbcpp at a035c4942ed9e5277833fe80e444406f959c3d88
- Go: go version go1.27.5 linux/amd64, GOAMD64=v3, GOGC=400
- Node.js: v26.15.1
- Discourse: discourse/discourse at d452f325649fb2daae49cdc103180b10a3bd0f14 (v2026.11.0)
- Epochtalk: epochtalk/epochtalk at 64f54150218021db8f60f4e7ff45a5fdf5c7dbea
- PHP: 8.5.14, OPcache with the tracing JIT
- Rust: rustc 1.100.1 (20ddd0171 2026-11-25), -C target-cpu=native, LTO
- Rust nightly: rustc 1.92.0-nightly (4068bafed 2025-10-20), -C target-cpu=native, LTO
- 10 rounds, each of which ran every benchmark once, for at least 500ms
- Function layouts used for the Go benchmarks, one per round: 10

## Real forum posts

The 8,000 anonymized forum posts in sample/anonymized.jsonl, rendered to HTML. Memory is only measured in Go.

| Library | Posts per second | MB per second | Memory | Allocations |
|---|--:|--:|--:|--:|
| pkg.termer.net/fast-bbcode (Go) | 2.27M | 607.0 | 2.48 MB | 8.02k |
| ya-bbcode (JS) | 900k | 240.6 | – | – |
| Azareal/Gosora (Go) | 689k | 184.2 | 41.9 MB | 84.4k |
| bbcode (JS) | 667k | 178.5 | – | – |
| genert/bbcode (PHP) | 616k | 164.7 | – | – |
| golonka/bbcodeparser (PHP) | 609k | 162.9 | – | – |
| usips/bbcode-rs (Rust) | 531k | 141.9 | – | – |
| PECL bbcode (C) | 484k | 129.5 | – | – |
| KitlerUA/bbparser (Go) | 468k | 125.2 | 48.8 MB | 31.7k |
| bbcode-parser (JS) | 411k | 109.8 | – | – |
| BBClash (Rust) | 342k | 91.4 | – | – |
| bbcode-compiler (JS) | 300k | 80.1 | – | – |
| vimagination/bbcode (Go) | 291k | 77.7 | 15.3 MB | 316k |
| jbbcode/jbbcode (PHP) | 255k | 68.3 | – | – |
| msg7086/lucid-bbcode (Go) | 242k | 64.7 | 90.0 MB | 277k |
| bbcodejs (JS) | 239k | 64.0 | – | – |
| frustra/bbcode (Go) | 197k | 52.7 | 182 MB | 460k |
| bulletin-board-code (JS) | 188k | 50.3 | – | – |
| bbcodelib (C++) | 181k | 48.4 | – | – |
| js-bbcode-parser (JS) | 171k | 45.8 | – | – |
| namreg/bbgo (Go) | 156k | 41.8 | 37.5 MB | 420k |
| xbbcode-parser (JS) | 148k | 39.5 | – | – |
| s9e/text-formatter (PHP) | 140k | 37.4 | – | – |
| bbscope (Rust) | 112k | 29.9 | – | – |
| Epochtalk (JS) | 110k | 29.4 | – | – |
| moechat/parser (Go) | 80.4k | 21.5 | 396 MB | 699k |
| vanilla/nbbc (PHP) | 77.4k | 20.7 | – | – |
| @bbob/html (JS) | 71.4k | 19.1 | – | – |
| nbbcjs (JS) | 47.4k | 12.7 | – | – |
| thunderer/shortcode (PHP) | 24.1k | 6.4 | – | – |
| Discourse (JS) | 14.9k | 4.0 | – | – |
| dracory/base/bbcode (Go) | 5.65k | 1.5 | 2.17 GB | 17.8M |
| mjohnson/decoda (PHP) | 3.50k | 0.9 | – | – |
| chriskonnertz/bbcode (PHP) | 2.94k | 0.8 | – | – |

## Posts rendered to HTML

Posts per second, for each kind of post in posts/posts.go. A library has no result for the kinds that it can't render, which posts.Unsupported lists.

| Library | one-liner | plain | reply | nested quotes | typical | code | list | article | rainbow |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| pkg.termer.net/fast-bbcode (Go) | 17.7M | 6.04M | 1.82M | 1.32M | 726k | 761k | 388k | 97.3k | 50.2k |
| ya-bbcode (JS) | 7.00M | 6.27M | 786k | 586k | 222k | 92.1k | 201k | 69.6k | 19.8k |
| KitlerUA/bbparser (Go) | 12.9M | 4.93M | 922k | 428k | 228k | – | 75.2k | 16.7k | 5.29k |
| golonka/bbcodeparser (PHP) | 1.09M | 886k | 686k | 346k | 279k | 188k | 178k | 62.9k | 45.3k |
| genert/bbcode (PHP) | 907k | 722k | 622k | 356k | 298k | 175k | 188k | 62.3k | 37.1k |
| Azareal/Gosora (Go) | 11.9M | 3.85M | 940k | – | – | – | – | 2.91k | – |
| bbcode (JS) | 4.13M | 3.33M | 413k | 329k | 157k | 83.1k | 71.9k | 45.3k | 13.2k |
| usips/bbcode-rs (Rust) | 6.19M | 597k | 636k | 333k | 216k | 78.6k | 88.4k | 13.8k | 16.1k |
| BBClash (Rust) | 2.43M | 794k | 525k | 290k | 169k | 23.3k | 67.2k | 16.2k | 10.4k |
| PECL bbcode (C) | 1.00M | 669k | 405k | 229k | 116k | 166k | 48.6k | 24.0k | 7.33k |
| bbcode-parser (JS) | 1.37M | 1.12M | 286k | – | – | 61.1k | – | – | – |
| vimagination/bbcode (Go) | 1.85M | 524k | 262k | 224k | 97.5k | 34.6k | 52.4k | 10.4k | 6.26k |
| js-bbcode-parser (JS) | 318k | 231k | 188k | 157k | 116k | 84.1k | – | 15.3k | 19.0k |
| msg7086/lucid-bbcode (Go) | 341k | 328k | 199k | 185k | 102k | 30.3k | 52.4k | 23.4k | 10.6k |
| jbbcode/jbbcode (PHP) | 1.95M | 1.70M | 144k | 108k | 39.3k | – | – | 8.60k | 1.94k |
| frustra/bbcode (Go) | 1.43M | 1.12M | 192k | 170k | 58.5k | 14.7k | – | 8.93k | 3.29k |
| bbcode-compiler (JS) | 708k | 732k | 221k | – | 81.7k | 8.38k | 40.2k | 20.4k | 4.30k |
| bbcodejs (JS) | 1.76M | 1.14M | 177k | 121k | 44.9k | 12.3k | 18.1k | 9.73k | 2.29k |
| bbcodelib (C++) | 1.40M | 131k | 291k | 93.2k | 92.7k | 24.1k | 35.5k | 3.77k | 5.58k |
| namreg/bbgo (Go) | 937k | 334k | 196k | 138k | 59.1k | 11.2k | 27.1k | 6.91k | 4.20k |
| moechat/parser (Go) | 9.19M | 5.98M | 27.0k | 327k | 14.0k | 55.4k | – | 1.30k | 345 |
| bulletin-board-code (JS) | 1.57M | 847k | 137k | 123k | 37.6k | 8.51k | 15.0k | 7.19k | 2.40k |
| bbscope (Rust) | 1.05M | 65.3k | 227k | 48.8k | 61.3k | 20.9k | 24.0k | 1.83k | 2.90k |
| Epochtalk (JS) | 3.49M | 1.51M | 52.1k | 34.9k | 13.9k | 16.4k | 4.97k | 4.38k | 1.14k |
| s9e/text-formatter (PHP) | 979k | 449k | 49.0k | 46.8k | 16.5k | 20.3k | 6.07k | 3.59k | 942 |
| xbbcode-parser (JS) | 335k | 266k | 63.6k | 40.8k | 18.4k | 32.7k | 5.65k | 5.45k | 1.37k |
| @bbob/html (JS) | 389k | 71.3k | 117k | 43.9k | 32.1k | 6.61k | 5.61k | 1.78k | 2.60k |
| vanilla/nbbc (PHP) | 695k | 297k | 40.2k | 30.5k | 12.7k | 11.5k | 5.37k | 2.37k | 626 |
| nbbcjs (JS) | 205k | 145k | 29.8k | 28.8k | 10.7k | 3.96k | 4.52k | 1.82k | 630 |
| Discourse (JS) | 92.6k | 39.4k | 25.8k | – | 10.6k | 36.0k | – | 1.03k | 965 |
| thunderer/shortcode (PHP) | 350k | 39.8k | 44.5k | 8.79k | 11.9k | 2.40k | 2.76k | 706 | 409 |
| chriskonnertz/bbcode (PHP) | 491k | 23.4k | 80.1k | 16.1k | 15.7k | 2.11k | 3.43k | 47 | 210 |
| mjohnson/decoda (PHP) | 62.2k | 52.0k | 30.0k | 18.5k | 9.14k | 22.1k | 2.58k | 164 | 101 |
| dracory/base/bbcode (Go) | 5.78k | 5.60k | 5.63k | – | 5.26k | 3.60k | 4.12k | 2.74k | 2.61k |

## Posts parsed into a tree

Posts per second, for libraries that can parse without rendering.

| Library | one-liner | plain | reply | nested quotes | typical | code | list | article | rainbow |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| pkg.termer.net/fast-bbcode (Go) | 53.7M | 50.3M | 7.55M | 5.83M | 2.62M | 1.77M | 1.11M | 555k | 109k |
| bbcpp (C++) | 8.84M | 4.68M | 818k | 453k | 211k | 55.0k | 116k | 33.7k | 7.09k |
| legendary-code/bbcode (Go) | 547k | 53.2k | 192k | 49.6k | 54.8k | 12.7k | 18.5k | 1.48k | 5.47k |
| bbcode-tagger (Rust) | 429k | 42.1k | 137k | 36.9k | 43.1k | 9.45k | 13.3k | 1.28k | 5.79k |
