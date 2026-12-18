//! Measures Rust libraries the same way as the Go benchmarks and harness/bench.h, and prints the results in Go's
//! format so that cmd/charts can read them. Each harness calls `main` with its contenders; see bench.h for the
//! arguments.

use std::hint::black_box;
use std::time::Instant;

pub struct Post {
    pub name: String,
    pub src: String,
}

/// A library. `make` creates a renderer once per benchmark, so that libraries which can reuse state between posts get
/// to do so. The renderer returns the HTML, or an empty string for parse-only contenders.
pub struct Contender {
    /// The name in the results. Spaces are written as "_", which cmd/charts turns back into spaces.
    pub name: &'static str,
    pub make: fn() -> Box<dyn FnMut(&str) -> String>,
}

/// Reads posts written by posts.WriteFile: a name, a newline, a length, a newline, the post and a newline.
pub fn read(path: &str) -> Vec<Post> {
    let data = std::fs::read(path).unwrap_or_else(|e| panic!("{path}: {e}"));
    let mut posts = Vec::new();
    let mut i = 0;
    let line = |i: &mut usize| {
        let end = *i + data[*i..].iter().position(|&b| b == b'\n').expect("truncated");
        let s = std::str::from_utf8(&data[*i..end]).unwrap().to_string();
        *i = end + 1;
        s
    };
    while i < data.len() {
        let name = line(&mut i);
        let len: usize = line(&mut i).parse().unwrap();
        let src = String::from_utf8(data[i..i + len].to_vec()).unwrap();
        i += len + 1;
        posts.push(Post { name, src });
    }
    posts
}

fn measure(label: &str, c: &Contender, posts: &[&str], count: u32, benchtime: f64) {
    let bytes: usize = posts.iter().map(|p| p.len()).sum();
    let mut render = (c.make)();
    for _ in 0..count {
        let mut n: u64 = 1;
        let t = loop {
            let start = Instant::now();
            for _ in 0..n {
                for p in posts {
                    black_box(render(black_box(p)));
                }
            }
            let t = start.elapsed().as_secs_f64();
            if t >= benchtime || n >= 1_000_000_000 {
                break t;
            }
            // Like Go: aim 20% past the bench time, growing at most 100 times, and at least by one.
            let want = if t > 0.0 { n as f64 * benchtime * 1.2 / t } else { n as f64 * 100.0 };
            n = (want.min(n as f64 * 100.0) as u64).max(n + 1);
        };
        println!(
            "Benchmark{label}\t{n}\t{:.1} ns/op\t{:.2} MB/s\t{:.0} posts/s",
            t * 1e9 / n as f64,
            bytes as f64 * n as f64 / t / 1e6,
            posts.len() as f64 * n as f64 / t
        );
    }
}

pub fn main(group: &str, contenders: &[Contender]) {
    let (mut outputs, mut count, mut benchtime, mut paths) = (false, 5, 0.5, Vec::new());
    let mut args = std::env::args().skip(1);
    while let Some(a) = args.next() {
        match a.as_str() {
            "-outputs" => outputs = true,
            "-count" => count = args.next().unwrap().parse().unwrap(),
            "-benchtime" => benchtime = args.next().unwrap().parse().unwrap(),
            _ => paths.push(a),
        }
    }
    assert!(paths.len() == 2, "usage: [-outputs] [-count n] [-benchtime s] kinds.txt corpus.txt|-");
    let kinds = read(&paths[0]);

    if outputs {
        for k in &kinds {
            for c in contenders {
                println!("--- {} / {}:\n{}", k.name, c.name, (c.make)()(&k.src));
            }
        }
        return;
    }
    for k in &kinds {
        for c in contenders {
            measure(&format!("{group}/{}/{}", k.name, c.name), c, &[k.src.as_str()], count, benchtime);
        }
    }
    if paths[1] != "-" {
        let corpus = read(&paths[1]);
        let srcs: Vec<&str> = corpus.iter().map(|p| p.src.as_str()).collect();
        for c in contenders {
            measure(&format!("Corpus/{}", c.name), c, &srcs, count, benchtime);
        }
    }
}
