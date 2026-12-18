// Benchmarks one JavaScript library the same way as the Go benchmarks, printing the results in Go's format so that
// cmd/charts can read them. bench-js runs it for each library in a new process, so that none of them affects another.
//
// Usage: node bench.mjs library [-outputs] [-count n] [-benchtime s] kinds.txt corpus.txt|-

import fs from 'node:fs';
import contenders from './contenders.mjs';

function fail(message) {
	console.error(`bench.mjs: ${message}`);
	process.exit(1);
}

/** Reads posts written by posts.WriteFile: a name, a newline, a length, a newline, the post and a newline. */
function readPosts(path) {
	const b = fs.readFileSync(path);
	const posts = [];
	let i = 0;
	const line = () => {
		const end = b.indexOf('\n', i);
		const s = b.toString('utf8', i, end);
		i = end + 1;
		return s;
	};
	while (i < b.length) {
		const name = line();
		const len = Number(line());
		if (b[i + len] !== 0x0a) {
			fail(`${path} is truncated`);
		}
		posts.push({ name, len, src: b.toString('utf8', i, i + len) });
		i += len + 1;
	}
	return posts;
}

// Adding up something from every result keeps V8 from optimizing the rendering away.
let sink = 0;

/** Prints one result line for each of count measurements, in which an operation renders every post. */
function measure(label, render, posts, count, benchtime) {
	const bytes = posts.reduce((sum, p) => sum + p.len, 0);
	const srcs = posts.map((p) => p.src);
	for (let k = 0; k < count; k++) {
		let n = 1;
		let t;
		for (;;) {
			const start = process.hrtime.bigint();
			for (let i = 0; i < n; i++) {
				for (const src of srcs) {
					// V8 may return a string that is still in pieces. Reading from it puts them together, as the
					// other languages' libraries already have.
					sink += render(src).charCodeAt(0) || 0;
				}
			}
			t = Number(process.hrtime.bigint() - start) / 1e9;
			if (t >= benchtime) {
				break;
			}
			// Like Go: aim 20% past the bench time, growing at most 100 times, and at least by one.
			n = Math.max(n + 1, Math.trunc(Math.min(n * 100, n * benchtime * 1.2 / t)));
		}
		console.log(`Benchmark${label}\t${n}\t${(t * 1e9 / n).toFixed(1)} ns/op\t` +
			`${(bytes * n / t / 1e6).toFixed(2)} MB/s\t${(srcs.length * n / t).toFixed(0)} posts/s`);
	}
}

const [lib, ...args] = process.argv.slice(2);
let outputs = false;
let count = 5;
let benchtime = 0.5;
const paths = [];
for (let i = 0; i < args.length; i++) {
	switch (args[i]) {
	case '-outputs': outputs = true; break;
	case '-count': count = Number(args[++i]); break;
	case '-benchtime': benchtime = Number(args[++i]); break;
	default: paths.push(args[i]);
	}
}
if (!Object.hasOwn(contenders, lib ?? '') || paths.length !== 2) {
	fail('usage: library [-outputs] [-count n] [-benchtime s] kinds.txt corpus.txt|-');
}

const render = contenders[lib]();
const name = `${lib}_(JS)`;
const kinds = readPosts(paths[0]);

if (outputs) {
	for (const post of kinds) {
		console.log(`--- ${post.name} / ${name}:\n${render(post.src)}`);
	}
} else {
	for (const post of kinds) {
		measure(`Compare/${post.name}/${name}`, render, [post], count, benchtime);
	}
	if (paths[1] !== '-') {
		measure(`Corpus/${name}`, render, readPosts(paths[1]), count, benchtime);
	}
	if (sink === 0) {
		fail(`${lib} rendered nothing`);
	}
}
