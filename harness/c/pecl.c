/*
 * Benchmarks the C library inside PHP's bbcode extension (PECL). PHP sites define the tags, so this defines tags like
 * the other libraries' defaults, with the flags that the extension's bbcode_create() sets. The library doesn't escape
 * HTML: PHP sites escape posts with htmlspecialchars() first, so that is done here too, and timed.
 */
#include "../bench.h"
#include "bbcode2.h"

static void rule(bbcode_parser_p p, long type, long flags, char *tag, char *open, char *close, char *def_arg,
		char *parents, char *children) {
	bbcode_parser_add_ruleset(p, type, flags, tag, (int)strlen(tag), open, (int)strlen(open), close,
			(int)strlen(close), def_arg, (int)strlen(def_arg), parents, (int)strlen(parents), children,
			(int)strlen(children), -1, NULL, NULL, NULL, NULL);
}

static void *make(void) {
	bbcode_parser_p p = bbcode_parser_create();
	bbcode_parser_set_flags(p, BBCODE_AUTO_CORRECT | BBCODE_ARG_DOUBLE_QUOTE | BBCODE_ARG_SINGLE_QUOTE |
			BBCODE_ARG_HTML_QUOTE | BBCODE_DEFAULT_SMILEYS_ON);
	rule(p, BBCODE_TYPE_NOARG, 0, "b", "<b>", "</b>", "", "all", "all");
	rule(p, BBCODE_TYPE_NOARG, 0, "i", "<i>", "</i>", "", "all", "all");
	rule(p, BBCODE_TYPE_NOARG, 0, "u", "<u>", "</u>", "", "all", "all");
	rule(p, BBCODE_TYPE_NOARG, 0, "s", "<s>", "</s>", "", "all", "all");
	rule(p, BBCODE_TYPE_OPTARG, 0, "url", "<a href=\"{PARAM}\">", "</a>", "{CONTENT}", "all", "!url");
	rule(p, BBCODE_TYPE_NOARG, 0, "img", "<img src=\"", "\">", "", "all", "");
	rule(p, BBCODE_TYPE_OPTARG, 0, "quote", "<blockquote><cite>{PARAM} said:</cite>", "</blockquote>", "", "all",
			"all");
	rule(p, BBCODE_TYPE_NOARG, 0, "code", "<pre><code>", "</code></pre>", "", "all", "");
	rule(p, BBCODE_TYPE_NOARG, 0, "list", "<ul>", "</ul>", "", "all", "*");
	rule(p, BBCODE_TYPE_NOARG, BBCODE_FLAGS_ONE_OPEN_PER_LEVEL, "*", "<li>", "</li>", "", "list", "all");
	rule(p, BBCODE_TYPE_ARG, 0, "color", "<span style=\"color:{PARAM}\">", "</span>", "", "all", "all");
	rule(p, BBCODE_TYPE_ARG, 0, "size", "<span class=\"size{PARAM}\">", "</span>", "", "all", "all");
	return p;
}

/* escape does what PHP's htmlspecialchars() does by default. */
static char *escape(const char *src, size_t len, size_t *out_len) {
	char *out = (char *)bench_malloc(len * 6 + 1), *o = out;
	for (size_t i = 0; i < len; i++) {
		const char *e;
		switch (src[i]) {
		case '<': e = "&lt;"; break;
		case '>': e = "&gt;"; break;
		case '&': e = "&amp;"; break;
		case '"': e = "&quot;"; break;
		case '\'': e = "&#039;"; break;
		default: *o++ = src[i]; continue;
		}
		size_t n = strlen(e);
		memcpy(o, e, n);
		o += n;
	}
	*o = 0;
	*out_len = (size_t)(o - out);
	return out;
}

static char *render(void *state, const char *src, size_t len, size_t *out_len) {
	size_t escaped_len;
	char *escaped = escape(src, len, &escaped_len);
	int n = 0;
	char *out = bbcode_parse((bbcode_parser_p)state, escaped, (int)escaped_len, &n);
	free(escaped);
	*out_len = (size_t)n;
	return out;
}

int main(int argc, char **argv) {
	bench_contender c[] = {{"PECL_bbcode_(C)", make, render}};
	return bench_main(argc, argv, "Compare", c, 1);
}
