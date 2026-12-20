//! Benchmarks the Rust libraries that build with stable Rust. Set BENCH_GROUP=Parse to benchmark the libraries that
//! only parse.

#[path = "../../bench.rs"]
mod bench;

use bench::Contender;
use std::sync::Arc;

const RENDER: &[Contender] = &[
    // The extended tags include [quote] and [code], which the default ones don't. It has no colors, so this adds them.
    Contender {
        name: "bbscope_(Rust)",
        make: || {
            let color = bbscope::ScopeInfo::basic(Arc::new(|open, body, _| {
                let color = open.as_ref().and_then(|c| c.name("attr")).map_or("", |m| m.as_str());
                if color.is_empty() || !color.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'#') {
                    return body.to_string();
                }
                format!(r#"<span style="color:{color}">{body}</span>"#)
            }));
            let mut added = Vec::new();
            bbscope::BBCode::add_tagmatcher(&mut added, "color", color, None, None).unwrap();
            let b = bbscope::BBCode::from_config(bbscope::BBCodeTagConfig::extended(), Some(added)).unwrap();
            Box::new(move |src| b.parse(src))
        },
    },
    // Its parse() makes a parser and a renderer for each post, so they are made once here instead.
    Contender {
        name: "usips/bbcode-rs_(Rust)",
        make: || {
            let (p, r) = (usips_bbcode::Parser::new(), usips_bbcode::Renderer::new());
            Box::new(move |src| r.render(&p.parse(src)))
        },
    },
];

const PARSE: &[Contender] = &[Contender {
    name: "bbcode-tagger_(Rust)",
    make: || {
        let p = bbcode_tagger::BBCode::default();
        Box::new(move |src| {
            std::hint::black_box(p.parse(src));
            String::new()
        })
    },
}];

fn main() {
    match std::env::var("BENCH_GROUP").as_deref() {
        Ok("Parse") => bench::main("Parse", PARSE),
        _ => bench::main("Compare", RENDER),
    }
}
