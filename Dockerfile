# syntax=docker/dockerfile:1.29@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Builds every benchmark, each in its own stage so that they build at the same time, into an image that runs them one
# after another. bench-docker.sh builds and runs it; see README.md.
#
# Every image, tool and library is pinned: the images by digest, which also pins the compilers and Git in them, and the
# libraries by commit or, for Go, Rust, PHP and JavaScript, by go.sum, Cargo.lock, composer.lock and package-lock.json.

ARG GO_IMAGE=golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c
ARG RUST_IMAGE=rust:1.100.1-trixie@sha256:197e079cca950a0a98a9f397bc58ba4a2f5880904437a92cd43c02bf42245401
ARG PHP_IMAGE=php:8.5.14-cli-trixie@sha256:1d4f9173ee258dfa94e0494c9ce250e09f22290d4c90ce5a0b7c18e3b17b49ce
ARG COMPOSER_IMAGE=composer:2.11.4@sha256:d301f89c4b4af25be5c735b80cac42e3caaa06c638006b10fa81ab39c4d92646
ARG NODE_IMAGE=node:26.15.1-trixie@sha256:f7efbd697621b9f37c18767f5e02f116b2301818fb967b56ee7c049fa5d64be4

# Every library is built to run as fast as it can on this machine, which is also the one that runs the benchmarks.
# These were the fastest flags for both C and C++ libraries, though only by a few percent.
ARG CFLAGS="-O3 -march=native -flto"

# Go: the benchmarks, as test binaries, and the command that runs everything.
FROM $GO_IMAGE AS go
ENV GOTOOLCHAIN=local GOFLAGS=-mod=readonly
WORKDIR /src/bbcode-benchmarks
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build <<EOF
set -eu
mkdir -p /out/bin /out/versions
# The newest instruction set level that this CPU supports, as -march=native does for C.
level=
if [ "$(go env GOARCH)" = amd64 ]; then
	level=v1
	has() { for f in "$@"; do grep -qw "$f" /proc/cpuinfo || return 1; done; }
	has cx16 lahf_lm popcnt sse4_1 sse4_2 ssse3 && level=v2
	[ $level = v2 ] && has avx avx2 bmi1 bmi2 f16c fma abm movbe xsave && level=v3
	export GOAMD64=$level
fi
# Where the linker puts a function can change its speed by 20%, so this links the benchmarks with ten layouts, for
# cmd/bench to use a different one in each round. The seeds are fixed, so that every build has the same ten.
for seed in 1 2 3 4 5 6 7 8 9 10; do
	go test -c -ldflags=-randlayout=$seed -o /out/bin/go.test.$seed ./harness/go
done
go build -o /out/bin/bench ./cmd/bench
echo "Go: $(go version)${level:+, GOAMD64=$level}, GOGC=400" > /out/versions/go
EOF

# C: the library inside PHP's bbcode extension (PECL).
FROM $GO_IMAGE AS pecl
ARG CFLAGS
ARG COMMIT=00a994e0837953dcd0294ca9de3741b7a4ae66cd
ADD --keep-git-dir=false https://github.com/esminis/php_pecl_bbcode.git#$COMMIT /lib
COPY harness/bench.h /src/harness/
COPY harness/c /src/harness/c
RUN <<EOF
set -eu
mkdir -p /out/bin /out/versions
cc $CFLAGS -w -I/lib/lib /src/harness/c/pecl.c /lib/lib/bbcode2.c /lib/lib/bstrlib.c -o /out/bin/pecl
echo "C compiler: $(cc --version | head -n 1), $CFLAGS" > /out/versions/c
echo "PECL bbcode: esminis/php_pecl_bbcode at $COMMIT" >> /out/versions/c
EOF

# C++: bbcodelib.
FROM $GO_IMAGE AS bbcodelib
ARG CFLAGS
ARG COMMIT=f237f1567c15bb23e68e0ce3100d230d50343094
ADD --keep-git-dir=false https://github.com/milahu/bbcodelib.git#$COMMIT /lib
COPY harness/bench.h /src/harness/
COPY harness/cpp /src/harness/cpp
RUN <<EOF
set -eu
mkdir -p /out/bin /out/versions
c++ $CFLAGS -w -std=c++17 -I/lib/bbcodelib /src/harness/cpp/bbcodelib.cpp /lib/bbcodelib/*.cpp -o /out/bin/bbcodelib
echo "C++ compiler: $(c++ --version | head -n 1), $CFLAGS" > /out/versions/cpp-bbcodelib
echo "bbcodelib: milahu/bbcodelib at $COMMIT" >> /out/versions/cpp-bbcodelib
EOF

# C++: bbcpp, which only parses.
FROM $GO_IMAGE AS bbcpp
ARG CFLAGS
ARG COMMIT=a035c4942ed9e5277833fe80e444406f959c3d88
ADD --keep-git-dir=false https://github.com/zethon/bbcpp.git#$COMMIT /lib
COPY harness/bench.h /src/harness/
COPY harness/cpp /src/harness/cpp
RUN <<EOF
set -eu
mkdir -p /out/bin /out/versions
c++ $CFLAGS -w -std=c++17 -I/lib/lib /src/harness/cpp/bbcpp.cpp /lib/lib/*.cpp -o /out/bin/bbcpp
echo "C++ compiler: $(c++ --version | head -n 1), $CFLAGS" > /out/versions/cpp-bbcpp
echo "bbcpp: zethon/bbcpp at $COMMIT" >> /out/versions/cpp-bbcpp
EOF

# Rust: the libraries that build with stable Rust, pinned by harness/rust/stable/Cargo.lock.
FROM $RUST_IMAGE AS rust-stable
# The Cargo.toml files also turn on link-time optimization and a single codegen unit.
ENV RUSTFLAGS="-C target-cpu=native"
COPY harness/rust /src/harness/rust
WORKDIR /src/harness/rust/stable
RUN --mount=type=cache,target=/usr/local/cargo/registry,sharing=locked <<EOF
set -eu
mkdir -p /out/bin /out/versions
cargo build --release --locked
cp target/release/bench-stable /out/bin/
echo "Rust: $(rustc --version), $RUSTFLAGS, LTO" > /out/versions/rust-1-stable
EOF

# Rust: BBClash, which needs nightly Rust. harness/rust/nightly/rust-toolchain.toml names the nightly toolchain.
FROM $RUST_IMAGE AS rust-nightly
ENV RUSTFLAGS="-C target-cpu=native"
COPY harness/rust /src/harness/rust
WORKDIR /src/harness/rust/nightly
RUN --mount=type=cache,target=/usr/local/cargo/registry,sharing=locked <<EOF
set -eu
mkdir -p /out/bin /out/versions
rustup toolchain install --profile minimal "$(sed -n 's/^channel = "\(.*\)"/\1/p' rust-toolchain.toml)"
cargo build --release --locked
cp target/release/bench-nightly /out/bin/
echo "Rust nightly: $(rustc --version), $RUSTFLAGS, LTO" > /out/versions/rust-2-nightly
EOF

# PHP: the libraries, pinned by harness/php/composer.lock.
FROM $COMPOSER_IMAGE AS php
COPY harness/php /out/php
WORKDIR /out/php
RUN <<EOF
set -eu
composer install --no-interaction --no-dev --no-scripts --no-plugins --optimize-autoloader
mkdir -p /out/bin
mv bench-php /out/bin/
EOF

# JavaScript: the libraries, pinned by harness/js/package-lock.json.
FROM $NODE_IMAGE AS js
COPY harness/js /out/js
WORKDIR /out/js
RUN <<EOF
set -eu
npm ci --ignore-scripts --no-fund --no-audit
rm -r discourse
mkdir -p /out/bin
mv bench-js /out/bin/
cp /usr/local/bin/node /out/bin/
EOF

# JavaScript: the forum Discourse's post renderer, bundled by the script that Discourse itself bundles it with for its
# server. harness/js/discourse/package-lock.json pins what that needs at the versions in Discourse's pnpm-lock.yaml. The
# list of modules is DISCOURSE_MODULES in its lib/pretty_text/core_bundle.rb.
FROM $NODE_IMAGE AS discourse
ARG VERSION=v2026.11.0
ARG COMMIT=d452f325649fb2daae49cdc103180b10a3bd0f14
WORKDIR /lib
# Only the files needed, since the whole repository is large.
RUN <<EOF
set -eu
git init -q .
git sparse-checkout set --no-cone /frontend/pretty-text-processor/ /frontend/discourse-markdown-it/ \
	/frontend/discourse/pretty-text/ /frontend/discourse/app/ /patches/
git fetch -q --depth 1 --filter=blob:none https://github.com/discourse/discourse.git $COMMIT
git -c remote.origin.url=https://github.com/discourse/discourse.git -c remote.origin.promisor=true \
	-c advice.detachedHead=false checkout -q FETCH_HEAD
EOF
COPY harness/js/discourse /lib/frontend/
RUN <<EOF
set -eu
cd frontend
npm ci --ignore-scripts --no-fund --no-audit
patch -p1 -d node_modules/xss < ../patches/xss@1.0.17.patch
ln -s ../discourse-markdown-it node_modules/discourse-markdown-it
mkdir -p /out/js/forums /out/versions
node pretty-text-processor/build.mjs --discourse-modules=deprecation-workflow,lib/avatar-utils,lib/case-converter,\
lib/escape,lib/get-url,lib/object,loader,static/markdown-it/features > /out/js/forums/discourse.js
echo "Discourse: discourse/discourse at $COMMIT ($VERSION)" > /out/versions/js-2-discourse
EOF

# JavaScript: the forum Epochtalk's BBCode parser.
FROM $NODE_IMAGE AS epochtalk
ARG COMMIT=64f54150218021db8f60f4e7ff45a5fdf5c7dbea
ADD --keep-git-dir=false https://github.com/epochtalk/epochtalk.git#$COMMIT:modules/ept-bbcode-parser/client \
	/out/js/forums/epochtalk
RUN <<EOF
set -eu
mkdir -p /out/versions
echo "Epochtalk: epochtalk/epochtalk at $COMMIT" > /out/versions/js-3-epochtalk
EOF

# The image that runs everything. It is PHP's, since the PHP benchmarks need PHP to run. The JavaScript ones need only
# the node binary, and the others only the C and C++ libraries, which are the same versions as in the Go image.
FROM $PHP_IMAGE
COPY --from=go /out /bench
COPY --from=pecl /out /bench
COPY --from=bbcodelib /out /bench
COPY --from=bbcpp /out /bench
COPY --from=rust-stable /out /bench
COPY --from=rust-nightly /out /bench
COPY --from=php /out /bench
COPY --from=js /out /bench
COPY --from=discourse /out /bench
COPY --from=epochtalk /out /bench
COPY sample /bench/sample
RUN <<EOF
set -eu
echo "Base image: $(. /etc/os-release && echo "$PRETTY_NAME")" > /bench/versions/base
echo "PHP: $(php -r 'echo PHP_VERSION;'), OPcache with the tracing JIT" > /bench/versions/php
echo "Node.js: $(/bench/bin/node --version)" > /bench/versions/js-1-node
EOF
ENTRYPOINT ["/bench/bin/bench"]
