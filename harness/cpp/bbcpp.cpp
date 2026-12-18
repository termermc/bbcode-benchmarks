// Benchmarks bbcpp, by zethon on GitHub, which parses BBCode into a tree but doesn't render it. Its documents can't be
// reused, so one is made for each post.
#include <string>

#include "../bench.h"
#include "BBDocument.h"

static void *make() {
	return nullptr;
}

static char *render(void *, const char *src, size_t len, size_t *out_len) {
	auto doc = bbcpp::BBDocument::create();
	doc->load(std::string(src, len));
	*out_len = 0;
	return nullptr;
}

int main(int argc, char **argv) {
	bench_contender c[] = {{"bbcpp_(C++)", make, render}};
	return bench_main(argc, argv, "Parse", c, 1);
}
