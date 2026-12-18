//! Benchmarks BBClash, which needs nightly Rust.

#[path = "../../bench.rs"]
mod bench;

use bench::Contender;

const RENDER: &[Contender] =
    &[Contender { name: "BBClash_(Rust)", make: || Box::new(|src| bbclash::bbcode_to_html(src)) }];

fn main() {
    bench::main("Compare", RENDER);
}
