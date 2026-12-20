<?php

// The PHP libraries to benchmark. Each function sets a library up and returns one that renders a post to HTML. Where a
// library comes with tags, those are used. Where it leaves them to its users, they are like the other libraries'.
// Where it has no quotes or no colors, they are added in the way that the library offers.

declare(strict_types=1);

use Thunder\Shortcode\EventContainer\EventContainer;
use Thunder\Shortcode\EventHandler\FilterRawEventHandler;
use Thunder\Shortcode\Events;
use Thunder\Shortcode\HandlerContainer\HandlerContainer;
use Thunder\Shortcode\Parser\RegularParser;
use Thunder\Shortcode\Processor\Processor;
use Thunder\Shortcode\Shortcode\ShortcodeInterface;

// For libraries whose tags are regular expressions, which replace until nothing matches. These match the innermost tag,
// so that nested tags are paired correctly. The possessive quantifiers keep long posts from exceeding PCRE's limits.
$innermost = fn(string $tag, string $option): string =>
	"/\\[$tag$option\\]((?:[^\\[]++|\\[(?!\\/?{$tag}[\\]=]))*+)\\[\\/$tag\\]/s";
$colorOption = '=(#[0-9A-Fa-f]{3,8}|[A-Za-z]+)';

return [
	// Its users pick the tags. Forums such as phpBB and Flarum build on it, with their own tags and more plugins than
	// this. They keep the parsed form of each post and only render it on each view, but here both are timed.
	's9e/text-formatter' => function (): Closure {
		$config = new s9e\TextFormatter\Configurator();
		$config->rootRules->enableAutoLineBreaks();
		foreach (['B', 'I', 'U', 'S', 'URL', 'IMG', 'QUOTE', 'CODE', 'LIST', '*', 'COLOR', 'SIZE'] as $tag) {
			$config->BBCodes->addFromRepository($tag);
		}
		// Its fastest renderer is PHP code made for these tags.
		$config->rendering->engine = 'PHP';
		['parser' => $parser, 'renderer' => $renderer] = $config->finalize();
		return fn(string $src): string => $renderer->render($parser->parse($src));
	},

	// It has no tags and doesn't escape HTML, so posts are escaped first, which is timed.
	'thunderer/shortcode' => function (): Closure {
		$wrap = fn(string $open, string $close) => fn(ShortcodeInterface $s) => $open . $s->getContent() . $close;
		$handlers = new HandlerContainer();
		$handlers->add('b', $wrap('<b>', '</b>'));
		$handlers->add('i', $wrap('<i>', '</i>'));
		$handlers->add('u', $wrap('<u>', '</u>'));
		$handlers->add('s', $wrap('<s>', '</s>'));
		$handlers->add('img', $wrap('<img src="', '">'));
		$handlers->add('code', $wrap('<pre><code>', '</code></pre>'));
		$handlers->add('list', $wrap('<ul>', '</ul>'));
		$handlers->add('*', $wrap('<li>', ''));
		$handlers->add('url', fn(ShortcodeInterface $s) =>
			'<a href="' . ($s->getBbCode() ?? $s->getContent()) . '">' . $s->getContent() . '</a>');
		$handlers->add('quote', fn(ShortcodeInterface $s) => '<blockquote>' .
			($s->getBbCode() === null ? '' : '<cite>' . $s->getBbCode() . ' said:</cite>') .
			$s->getContent() . '</blockquote>');
		$handlers->add('color', fn(ShortcodeInterface $s) =>
			'<span style="color:' . $s->getBbCode() . '">' . $s->getContent() . '</span>');
		$handlers->add('size', fn(ShortcodeInterface $s) =>
			'<span class="size' . $s->getBbCode() . '">' . $s->getContent() . '</span>');
		$events = new EventContainer();
		$events->addListener(Events::FILTER_SHORTCODES, new FilterRawEventHandler(['code', 'img']));
		$processor = (new Processor(new RegularParser(), $handlers))->withEventContainer($events);
		return fn(string $src): string => $processor->process(htmlspecialchars($src));
	},

	// Its strict mode, which is the default, only accepts attributes in quotes, as in [url="…"], which few posts use.
	'mjohnson/decoda' => function (): Closure {
		$decoda = (new Decoda\Decoda('', ['strictMode' => false]))->defaults();
		return fn(string $src): string => $decoda->reset($src)->parse();
	},

	// It has no quotes, so this adds them.
	'jbbcode/jbbcode' => function (): Closure {
		$parser = new JBBCode\Parser();
		$parser->addCodeDefinitionSet(new JBBCode\DefaultCodeDefinitionSet());
		$parser->addBBCode('quote', '<blockquote>{param}</blockquote>');
		$parser->addBBCode('quote', '<blockquote><cite>{option} said:</cite>{param}</blockquote>', true);
		return fn(string $src): string => $parser->parse($src)->getAsHtml();
	},

	// It has no colors, and its quotes can't have an author, so this adds both.
	'genert/bbcode' => function () use ($innermost, $colorOption): Closure {
		$bbcode = new Genert\BBCode\BBCode();
		$bbcode->addParser('color', $innermost('color', $colorOption), '<span style="color:$1">$2</span>', '$2');
		$bbcode->addParser('namedquote', $innermost('quote', '=([^\]]+)'),
			'<blockquote><cite>$1 said:</cite>$2</blockquote>', '$2');
		return fn(string $src): string => $bbcode->convertToHtml($src);
	},

	'chriskonnertz/bbcode' => function (): Closure {
		$bbcode = new ChrisKonnertz\BBCode\BBCode();
		return fn(string $src): string => $bbcode->render($src);
	},

	'vanilla/nbbc' => function (): Closure {
		$bbcode = new Nbbc\BBCode();
		return fn(string $src): string => $bbcode->parse($src);
	},

	// Its colors can only be hexadecimal, so this replaces them with ones that can have names too.
	'golonka/bbcodeparser' => function () use ($innermost, $colorOption): Closure {
		$bbcode = new Golonka\BBCode\BBCodeParser();
		$bbcode->setParser('color', $innermost('color', $colorOption), '<font color="$1">$2</font>', '$2');
		return fn(string $src): string => $bbcode->parse($src);
	},
];
