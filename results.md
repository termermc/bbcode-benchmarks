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

## Real forum posts

The 8,000 anonymized forum posts in sample/anonymized.jsonl, rendered to HTML. Memory is only measured in Go.

| Library | Posts per second | MB per second | Memory | Allocations |
|---|--:|--:|--:|--:|
| fast-bbcode (Go) | 2.24M | 597.8 | 2.48 MB | 8.02k |
| ya-bbcode (JS) | 784k | 209.6 | – | – |
| Azareal/Gosora (Go) | 703k | 188.1 | 41.9 MB | 84.4k |
| genert/bbcode (PHP) | 629k | 168.1 | – | – |
| golonka/bbcodeparser (PHP) | 585k | 156.5 | – | – |
| bbcode (JS) | 569k | 152.2 | – | – |
| usips/bbcode-rs (Rust) | 532k | 142.3 | – | – |
| PECL bbcode (C) | 484k | 129.4 | – | – |
| KitlerUA/bbparser (Go) | 464k | 124.2 | 48.2 MB | 28.8k |
| bbcode-parser (JS) | 357k | 95.4 | – | – |
| BBClash (Rust) | 342k | 91.5 | – | – |
| vimagination/bbcode (Go) | 300k | 80.2 | 15.3 MB | 316k |
| msg7086/lucid-bbcode (Go) | 257k | 68.8 | 89.9 MB | 269k |
| bbcode-compiler (JS) | 242k | 64.6 | – | – |
| jbbcode/jbbcode (PHP) | 235k | 62.8 | – | – |
| bbcodejs (JS) | 210k | 56.1 | – | – |
| frustra/bbcode (Go) | 209k | 55.9 | 182 MB | 460k |
| bbcodelib (C++) | 180k | 48.2 | – | – |
| js-bbcode-parser (JS) | 174k | 46.4 | – | – |
| namreg/bbgo (Go) | 166k | 44.3 | 37.5 MB | 420k |
| bulletin-board-code (JS) | 158k | 42.3 | – | – |
| xbbcode-parser (JS) | 129k | 34.5 | – | – |
| s9e/text-formatter (PHP) | 123k | 32.9 | – | – |
| bbscope (Rust) | 114k | 30.5 | – | – |
| Epochtalk (JS) | 95.8k | 25.6 | – | – |
| moechat/parser (Go) | 84.4k | 22.6 | 396 MB | 696k |
| vanilla/nbbc (PHP) | 72.3k | 19.4 | – | – |
| @bbob/html (JS) | 61.1k | 16.3 | – | – |
| nbbcjs (JS) | 42.2k | 11.3 | – | – |
| thunderer/shortcode (PHP) | 21.5k | 5.7 | – | – |
| Discourse (JS) | 13.1k | 3.5 | – | – |
| dracory/base/bbcode (Go) | 6.01k | 1.6 | 2.17 GB | 17.8M |
| mjohnson/decoda (PHP) | 3.34k | 0.9 | – | – |
| chriskonnertz/bbcode (PHP) | 2.75k | 0.7 | – | – |

## Posts rendered to HTML

Posts per second, for each kind of post in posts/posts.go.

| Library | one-liner | plain | reply | quotes | typical | code | list | article | rainbow |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| fast-bbcode (Go) | 11.9M | 4.14M | 1.85M | 1.35M | 754k | 716k | 389k | 93.2k | 50.8k |
| genert/bbcode (PHP) | 908k | 735k | 608k | 689k | 341k | 168k | 177k | 61.0k | 159k |
| golonka/bbcodeparser (PHP) | 1.01M | 812k | 631k | 322k | 281k | 176k | 165k | 57.8k | 117k |
| ya-bbcode (JS) | 6.32M | 5.65M | 674k | 506k | 194k | 79.1k | 168k | 59.0k | 20.1k |
| bbcode (JS) | 3.71M | 2.97M | 337k | 268k | 136k | 71.2k | 61.6k | 38.9k | 11.5k |
| usips/bbcode-rs (Rust) | 6.44M | 628k | 650k | 341k | 220k | 81.7k | 89.7k | 14.4k | 15.4k |
| msg7086/lucid-bbcode (Go) | 362k | 345k | 209k | 196k | 108k | 30.6k | 53.5k | 24.1k | 18.1k |
| js-bbcode-parser (JS) | 310k | 228k | 177k | 213k | 112k | 78.9k | 89.9k | 14.6k | 17.0k |
| PECL bbcode (C) | 997k | 670k | 398k | 223k | 116k | 161k | 47.8k | 23.3k | 7.30k |
| BBClash (Rust) | 2.39M | 786k | 513k | 286k | 167k | 23.0k | 67.1k | 16.0k | 10.3k |
| vimagination/bbcode (Go) | 1.89M | 518k | 278k | 225k | 104k | 34.5k | 53.7k | 10.5k | 7.13k |
| bbcode-parser (JS) | 1.25M | 1.02M | 253k | 171k | 149k | 53.7k | 51.4k | 36.4k | 3.48k |
| KitlerUA/bbparser (Go) | 11.9M | 4.80M | 922k | 1.48M | 266k | 8.74k | 76.7k | 17.0k | 5.58k |
| Azareal/Gosora (Go) | 11.3M | 3.83M | 924k | 590k | 317k | 155k | 290k | 2.61k | 44.7k |
| namreg/bbgo (Go) | 1.05M | 357k | 217k | 149k | 64.9k | 12.4k | 29.5k | 7.21k | 4.61k |
| frustra/bbcode (Go) | 1.61M | 1.21M | 208k | 180k | 62.0k | 15.2k | 29.4k | 9.27k | 3.46k |
| bbcodelib (C++) | 1.40M | 129k | 292k | 93.4k | 93.0k | 24.3k | 35.6k | 3.75k | 5.56k |
| bbcode-compiler (JS) | 617k | 612k | 192k | 156k | 68.3k | 7.23k | 32.1k | 16.3k | 3.42k |
| bbcodejs (JS) | 1.55M | 1.01M | 163k | 107k | 39.1k | 10.1k | 14.9k | 8.42k | 2.04k |
| bulletin-board-code (JS) | 1.36M | 762k | 121k | 107k | 32.5k | 7.27k | 13.0k | 6.26k | 2.02k |
| jbbcode/jbbcode (PHP) | 1.77M | 1.54M | 130k | 111k | 34.8k | 9.37k | 18.4k | 7.72k | 1.69k |
| bbscope (Rust) | 1.10M | 67.7k | 232k | 50.3k | 64.0k | 21.8k | 24.5k | 1.90k | 3.30k |
| xbbcode-parser (JS) | 295k | 237k | 55.8k | 36.3k | 16.2k | 28.5k | 4.87k | 4.66k | 1.15k |
| @bbob/html (JS) | 330k | 59.6k | 96.8k | 37.0k | 27.8k | 5.61k | 4.92k | 1.58k | 2.26k |
| Epochtalk (JS) | 3.07M | 1.35M | 46.8k | 31.2k | 12.1k | 14.0k | 4.30k | 3.72k | 964 |
| s9e/text-formatter (PHP) | 858k | 400k | 44.7k | 42.9k | 15.2k | 19.1k | 5.69k | 3.22k | 845 |
| dracory/base/bbcode (Go) | 6.08k | 5.88k | 5.95k | 5.79k | 5.48k | 3.76k | 4.30k | 2.82k | 2.65k |
| Discourse (JS) | 82.0k | 34.9k | 22.6k | 19.8k | 9.67k | 30.7k | 4.69k | 918 | 1.72k |
| vanilla/nbbc (PHP) | 626k | 272k | 37.7k | 28.6k | 11.8k | 10.4k | 5.14k | 2.24k | 597 |
| nbbcjs (JS) | 180k | 130k | 26.6k | 25.6k | 9.12k | 3.38k | 3.95k | 1.59k | 555 |
| moechat/parser (Go) | 8.54M | 5.47M | 29.0k | 469k | 15.1k | 58.9k | 8.41k | 1.37k | 370 |
| thunderer/shortcode (PHP) | 321k | 35.6k | 41.3k | 8.10k | 11.0k | 2.16k | 2.49k | 640 | 376 |
| mjohnson/decoda (PHP) | 53.8k | 47.6k | 27.5k | 17.2k | 8.52k | 21.8k | 2.43k | 155 | 94 |
| chriskonnertz/bbcode (PHP) | 451k | 21.9k | 75.3k | 15.2k | 14.7k | 1.96k | 3.19k | 44 | 197 |

## Posts parsed into a tree

Posts per second, for libraries that can parse without rendering.

| Library | one-liner | plain | reply | quotes | typical | code | list | article | rainbow |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| fast-bbcode (Go) | 39.5M | 39.4M | 7.42M | 5.74M | 2.64M | 1.75M | 1.10M | 546k | 107k |
| bbcpp (C++) | 8.78M | 4.68M | 816k | 452k | 211k | 55.1k | 116k | 33.9k | 7.09k |
| legendary-code/bbcode (Go) | 551k | 53.9k | 196k | 50.0k | 55.6k | 12.9k | 18.8k | 1.48k | 5.46k |
| bbcode-tagger (Rust) | 421k | 41.5k | 136k | 35.7k | 42.2k | 9.35k | 13.0k | 1.25k | 5.71k |
