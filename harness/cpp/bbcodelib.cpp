// Benchmarks bbcodelib, by Igor Franchuk, with its default tags. It reads only from streams, so each post is wrapped in
// one, as its users have to.
//
// A parser never forgets the tags it has parsed, so it slows down with every post. Rather than making a parser for
// each post, which would also time loading its tags, this clears the list after each post, which the library's own
// parse() should do. The list is private, but C++ lets an explicit template instantiation name it.
#include <iostream>
#include <istream>
#include <map>
#include <sstream>
#include <stack>
#include <stdexcept>
#include <string>
#include <vector>

#include "bbcode_parser.h"

#include "../bench.h"

template <auto member> struct expose {
	friend auto parsed_tags() { return member; }
};
auto parsed_tags();
template struct expose<&bbcode::parser::_parsed_tags>;

struct state {
	bbcode::parser parser;
	std::string html;
};

static void *make() {
	return new state();
}

static char *render(void *s, const char *src, size_t len, size_t *out_len) {
	auto *st = static_cast<state *>(s);
	std::stringstream in(std::string(src, len));
	st->parser.source_stream(in);
	st->parser.parse();
	(st->parser.*parsed_tags()).clear();
	st->html = st->parser.content();
	*out_len = st->html.size();
	return st->html.data();
}

int main(int argc, char **argv) {
	bench_contender c[] = {{"bbcodelib_(C++)", make, render, 1}};
	return bench_main(argc, argv, "Compare", c, 1);
}
