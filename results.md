# Benchmark results

Medians of every run, on one thread. Written by `bench-docker.sh`; see README.md.

## Environment

- CPU: Intel(R) Xeon(R) W-11855M CPU @ 3.20GHz, 12 threads
- Kernel: Linux 7.3.8-arch1-1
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
| fast-bbcode (Go) | 2.18M | 584.0 | 2.48 MB | 8.02k |
| ya-bbcode (JS) | 883k | 236.3 | – | – |
| Azareal/Gosora (Go) | 691k | 184.9 | 41.9 MB | 84.4k |
| genert/bbcode (PHP) | 682k | 182.5 | – | – |
| bbcode (JS) | 664k | 177.5 | – | – |
| golonka/bbcodeparser (PHP) | 626k | 167.5 | – | – |
| usips/bbcode-rs (Rust) | 528k | 141.1 | – | – |
| PECL bbcode (C) | 482k | 129.0 | – | – |
| KitlerUA/bbparser (Go) | 469k | 125.4 | 48.2 MB | 28.8k |
| bbcode-parser (JS) | 407k | 108.8 | – | – |
| BBClash (Rust) | 337k | 90.2 | – | – |
| bbcode-compiler (JS) | 299k | 79.8 | – | – |
| vimagination/bbcode (Go) | 292k | 78.0 | 15.3 MB | 316k |
| jbbcode/jbbcode (PHP) | 260k | 69.4 | – | – |
| msg7086/lucid-bbcode (Go) | 245k | 65.6 | 89.9 MB | 269k |
| bbcodejs (JS) | 236k | 63.2 | – | – |
| frustra/bbcode (Go) | 199k | 53.2 | 182 MB | 460k |
| js-bbcode-parser (JS) | 190k | 50.8 | – | – |
| bulletin-board-code (JS) | 188k | 50.3 | – | – |
| bbcodelib (C++) | 180k | 48.3 | – | – |
| namreg/bbgo (Go) | 157k | 42.0 | 37.5 MB | 420k |
| xbbcode-parser (JS) | 147k | 39.4 | – | – |
| s9e/text-formatter (PHP) | 138k | 36.9 | – | – |
| bbscope (Rust) | 114k | 30.4 | – | – |
| Epochtalk (JS) | 108k | 28.9 | – | – |
| moechat/parser (Go) | 80.8k | 21.6 | 396 MB | 696k |
| vanilla/nbbc (PHP) | 78.1k | 20.9 | – | – |
| @bbob/html (JS) | 72.5k | 19.4 | – | – |
| nbbcjs (JS) | 46.7k | 12.5 | – | – |
| thunderer/shortcode (PHP) | 23.9k | 6.4 | – | – |
| Discourse (JS) | 15.0k | 4.0 | – | – |
| dracory/base/bbcode (Go) | 5.66k | 1.5 | 2.17 GB | 17.8M |
| mjohnson/decoda (PHP) | 3.50k | 0.9 | – | – |
| chriskonnertz/bbcode (PHP) | 2.93k | 0.8 | – | – |

## Posts rendered to HTML

Posts per second, for each kind of post in posts/posts.go.

| Library | one-liner | plain | reply | quotes | typical | code | list | article | rainbow |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| fast-bbcode (Go) | 10.6M | 4.19M | 1.83M | 1.33M | 724k | 698k | 389k | 94.2k | 49.9k |
| genert/bbcode (PHP) | 991k | 793k | 663k | 748k | 379k | 183k | 196k | 66.3k | 170k |
| golonka/bbcodeparser (PHP) | 1.08M | 873k | 688k | 347k | 300k | 188k | 177k | 62.1k | 124k |
| ya-bbcode (JS) | 6.94M | 6.16M | 757k | 574k | 219k | 92.9k | 197k | 68.7k | 23.2k |
| bbcode (JS) | 4.13M | 3.38M | 414k | 327k | 157k | 82.8k | 71.9k | 45.1k | 13.1k |
| js-bbcode-parser (JS) | 352k | 253k | 199k | 236k | 126k | 88.1k | 100k | 16.3k | 19.2k |
| usips/bbcode-rs (Rust) | 6.33M | 615k | 637k | 336k | 215k | 80.2k | 87.9k | 14.2k | 15.2k |
| msg7086/lucid-bbcode (Go) | 349k | 334k | 202k | 188k | 104k | 30.1k | 52.3k | 23.4k | 18.1k |
| PECL bbcode (C) | 995k | 667k | 404k | 229k | 115k | 164k | 48.3k | 24.4k | 7.30k |
| BBClash (Rust) | 2.36M | 775k | 508k | 285k | 164k | 22.6k | 67.3k | 15.9k | 10.1k |
| vimagination/bbcode (Go) | 1.91M | 524k | 264k | 225k | 98.4k | 34.7k | 52.5k | 10.4k | 6.56k |
| bbcode-parser (JS) | 1.47M | 1.17M | 282k | 192k | 166k | 60.9k | 58.1k | 40.9k | 3.93k |
| Azareal/Gosora (Go) | 11.5M | 3.84M | 933k | 582k | 308k | 148k | 282k | 2.99k | 43.7k |
| KitlerUA/bbparser (Go) | 12.3M | 4.88M | 909k | 1.52M | 250k | 8.92k | 74.9k | 16.8k | 5.36k |
| bbcode-compiler (JS) | 705k | 728k | 220k | 185k | 81.3k | 8.35k | 40.2k | 20.4k | 4.27k |
| namreg/bbgo (Go) | 952k | 342k | 198k | 139k | 59.6k | 11.4k | 27.2k | 6.89k | 4.18k |
| frustra/bbcode (Go) | 1.44M | 1.12M | 193k | 168k | 58.4k | 14.3k | 28.1k | 8.91k | 3.35k |
| bbcodelib (C++) | 1.38M | 129k | 287k | 93.4k | 93.7k | 24.2k | 35.7k | 3.77k | 5.63k |
| bbcodejs (JS) | 1.73M | 1.12M | 176k | 118k | 44.0k | 12.1k | 17.4k | 9.65k | 2.28k |
| bulletin-board-code (JS) | 1.56M | 851k | 137k | 123k | 37.5k | 8.39k | 14.9k | 7.12k | 2.39k |
| jbbcode/jbbcode (PHP) | 1.93M | 1.68M | 143k | 124k | 38.3k | 10.3k | 20.1k | 8.40k | 1.83k |
| bbscope (Rust) | 1.07M | 66.7k | 230k | 49.9k | 63.3k | 21.4k | 24.4k | 1.90k | 3.26k |
| xbbcode-parser (JS) | 332k | 264k | 63.1k | 40.8k | 18.5k | 32.3k | 5.61k | 5.39k | 1.35k |
| @bbob/html (JS) | 392k | 70.8k | 116k | 43.7k | 32.1k | 6.60k | 5.62k | 1.78k | 2.63k |
| Epochtalk (JS) | 3.49M | 1.48M | 51.5k | 34.4k | 13.7k | 16.2k | 4.89k | 4.32k | 1.12k |
| s9e/text-formatter (PHP) | 936k | 434k | 48.1k | 46.1k | 16.4k | 20.2k | 6.07k | 3.48k | 917 |
| Discourse (JS) | 92.7k | 39.3k | 25.8k | 22.7k | 10.9k | 36.0k | 5.40k | 1.04k | 1.95k |
| dracory/base/bbcode (Go) | 5.83k | 5.65k | 5.69k | 5.50k | 5.26k | 3.54k | 4.16k | 2.76k | 2.60k |
| vanilla/nbbc (PHP) | 681k | 295k | 40.6k | 30.7k | 12.8k | 11.4k | 5.47k | 2.36k | 631 |
| nbbcjs (JS) | 203k | 145k | 29.1k | 28.5k | 10.5k | 3.90k | 4.49k | 1.79k | 622 |
| moechat/parser (Go) | 9.13M | 5.84M | 27.0k | 461k | 14.1k | 55.3k | 7.82k | 1.30k | 345 |
| thunderer/shortcode (PHP) | 351k | 39.2k | 44.5k | 8.72k | 11.8k | 2.33k | 2.73k | 700 | 408 |
| mjohnson/decoda (PHP) | 61.1k | 51.1k | 29.5k | 18.3k | 9.12k | 23.6k | 2.59k | 164 | 101 |
| chriskonnertz/bbcode (PHP) | 482k | 23.3k | 79.9k | 16.0k | 15.6k | 2.10k | 3.42k | 47 | 209 |

## Posts parsed into a tree

Posts per second, for libraries that can parse without rendering.

| Library | one-liner | plain | reply | quotes | typical | code | list | article | rainbow |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| fast-bbcode (Go) | 39.7M | 39.5M | 7.36M | 5.72M | 2.62M | 1.77M | 1.08M | 545k | 106k |
| bbcpp (C++) | 8.87M | 4.74M | 823k | 456k | 215k | 56.1k | 118k | 34.3k | 7.21k |
| legendary-code/bbcode (Go) | 541k | 53.3k | 191k | 49.4k | 54.3k | 12.6k | 18.8k | 1.47k | 5.32k |
| bbcode-tagger (Rust) | 418k | 41.5k | 135k | 35.8k | 42.3k | 9.32k | 12.9k | 1.25k | 5.69k |
