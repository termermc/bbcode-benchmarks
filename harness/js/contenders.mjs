// The JavaScript libraries to benchmark, and the parsers of two forums written in JavaScript. Each function sets one up
// and returns a function that renders a post to HTML. All of them come with tags, which are used as they are.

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
		// The server makes a new engine for every post, but the editor's preview keeps one, as this does.
		const engine = DiscourseMarkdownIt.withDefaultFeatures().withOptions({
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

	'js-bbcode-parser': () => {
		const parser = load('js-bbcode-parser');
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

	'ya-bbcode': () => {
		const YaBBCode = load('ya-bbcode');
		const parser = new YaBBCode();
		return (src) => parser.parse(src);
	},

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
