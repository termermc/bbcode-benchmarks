// The JavaScript libraries to benchmark, and the parsers of two forums written in JavaScript. Each function sets one up
// and returns a function that renders a post to HTML. All of them come with tags, which are used as they are. Where
// a library has no quotes or no colors, they are added in the way that the library offers, if it has one.

import fs from 'node:fs';
import { createRequire } from 'node:module';
import vm from 'node:vm';

const require = createRequire(import.meta.url);

/** Gets the default export of a module that may have been compiled from an ES module. */
const load = (name) => {
	const m = require(name);
	return m.default ?? m;
};

/** Escapes what PHP's htmlspecialchars() does by default, for the library that expects posts to be escaped. */
const entities = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#039;' };
const escape = (src) => src.replace(/[&<>"']/g, (c) => entities[c]);

/** The colors allowed where they are added to a library: names and hexadecimal ones. */
const safeColor = /^(#[0-9a-f]{3,8}|[a-z]+)$/i;

export default {
	// Discourse renders posts on its server with this bundle, which its own build script made. It handles Markdown and
	// HTML as well as BBCode. Nothing here has a database, so looking up users, topics, uploads and hashtags finds
	// nothing at once.
	'Discourse': () => {
		const nothing = () => undefined;
		globalThis.window = globalThis;
		globalThis.__PRETTY_TEXT = true;
		globalThis.__Ruby = { t: (key) => key };
		vm.runInThisContext(fs.readFileSync(new URL('forums/discourse.js', import.meta.url), 'utf8'));
		const DiscourseMarkdownIt = globalThis.require('discourse-markdown-it/index').default;
		// It has no colors, so this adds them as a plugin would.
		const color = {
			id: 'color',
			priority: 0,
			setup(helper) {
				helper.registerPlugin((md) => {
					md.inline.bbcode.ruler.push('color', {
						tag: 'color',
						wrap(open, close, { attrs }) {
							const color = attrs._default;
							if (!safeColor.test(color)) {
								return;
							}
							Object.assign(open, {
								type: 'color_open', tag: 'span', nesting: 1, content: '', attrs: [['style', `color:${color}`]],
							});
							Object.assign(close, { type: 'color_close', tag: 'span', nesting: -1, content: '' });
						},
					});
				});
				// Its HTML sanitizer would remove the style otherwise.
				helper.allowList({
					custom: (tag, name, value) =>
						tag === 'span' && name === 'style' && value.startsWith('color:') && safeColor.test(value.slice(6)),
				});
			},
		};
		// The server makes a new engine for every post, but the editor's preview keeps one, as this does.
		const engine = DiscourseMarkdownIt.withCustomFeatures([color]).withOptions({
			// The defaults in Discourse's config/site_settings.yml.
			siteSettings: {
				allowed_href_schemes: '',
				allowed_iframes: 'https://www.google.com/maps/embed?|https://www.openstreetmap.org/export/embed.html?|' +
					'https://calendar.google.com/calendar/embed?|https://codepen.io/*/embed/preview/|' +
					'https://www.instagram.com/|https://open.spotify.com/',
				default_code_lang: 'auto',
				emoji_set: 'twitter',
				enable_emoji: true,
				enable_emoji_shortcuts: true,
				enable_inline_emoji_translation: false,
				enable_markdown_linkify: true,
				enable_markdown_typographer: true,
				enable_mentions: true,
				external_emoji_url: '',
				markdown_linkify_tlds: 'com|net|org|io|onion|co|tv|ru|cn|us|uk|me|de|fr|fi|gov',
				markdown_typographer_quotation_marks: '“|”|‘|’',
				secure_uploads: false,
				traditional_markdown_linebreaks: false,
				unicode_usernames: false,
			},
			getURL: (url) => url,
			formatUsername: (username) => username,
			getCurrentUser: nothing,
			getTopicInfo: nothing,
			hashtagLookup: nothing,
			lookupAvatar: () => '',
			lookupPrimaryUserGroup: () => '',
			lookupUploadUrls: () => ({}),
			customEmoji: {},
			customEmojiTranslation: {},
			emojiDenyList: [],
			hashtagIcons: {},
			hashtagLookupLimit: 20,
			hashtagTypesInPriorityOrder: ['category', 'tag'],
		});
		return (src) => engine.cook(src);
	},

	// Called as Epochtalk's server calls it.
	'Epochtalk': () => {
		const parser = require('./forums/epochtalk/parser.js');
		return (src) => parser.parse(src);
	},

	'@bbob/html': () => {
		const toHTML = load('@bbob/html');
		const preset = load('@bbob/preset-html5')();
		return (src) => toHTML(src, preset);
	},

	'bbcodejs': () => {
		const { Parser } = require('bbcodejs');
		const parser = new Parser();
		return (src) => parser.toHTML(src);
	},

	// It has no quotes, so this adds them, with patterns like its own: they match the innermost tag, and it replaces until
	// nothing matches. It has escaped the post by then.
	'js-bbcode-parser': () => {
		const Parser = load('js-bbcode-parser/parser');
		const content = '((?:(?!\\[quote[\\]=\\s])[\\s\\S])+?)';
		const parser = new Parser({
			...load('js-bbcode-parser/codes'),
			[`\\[quote\\]${content}\\[/quote\\]`]: '<blockquote>$1</blockquote>',
			[`\\[quote=([^\\[\\]]+)\\]${content}\\[/quote\\]`]: '<blockquote><cite>$1 said:</cite>$2</blockquote>',
		});
		return (src) => parser.parse(src);
	},

	// Its source says that posts must be HTML-encoded, so they are escaped first, which is timed. It calls back before
	// it returns.
	'bbcode': () => {
		const bbcode = require('bbcode');
		let html;
		const done = (result) => {
			html = result;
		};
		return (src) => {
			bbcode.parse(escape(src), done);
			return html;
		};
	},

	// It has no colors, so this adds them.
	'ya-bbcode': () => {
		const YaBBCode = load('ya-bbcode');
		const parser = new YaBBCode();
		parser.registerTag('color', {
			type: 'replace',
			open: (color) => safeColor.test(color) ? `<span style="color:${color}">` : '<span>',
			close: '</span>',
		});
		return (src) => parser.parse(src);
	},

	// It has no quotes or colors, and they can't be added: it only recognizes options in quotes, as in [color="red"], so
	// [color=red] would stay as text, and a closing tag without an opening one makes it give up on the whole post.
	'bbcode-parser': () => {
		const BBCodeParser = require('bbcode-parser');
		const parser = new BBCodeParser(BBCodeParser.defaultTags());
		return (src) => parser.parseString(src);
	},

	'xbbcode-parser': () => {
		const XBBCODE = require('xbbcode-parser');
		return (src) => XBBCODE.process({ text: src }).html;
	},

	'bulletin-board-code': () => {
		const { Parser } = require('bulletin-board-code');
		const parser = new Parser();
		return (src) => parser.toHTML(src);
	},

	'bbcode-compiler': () => {
		const { generateHtml } = require('bbcode-compiler');
		return (src) => generateHtml(src);
	},

	'nbbcjs': () => {
		const BBCode = load('nbbcjs');
		const bbcode = new BBCode();
		return (src) => bbcode.parse(src);
	},
};
