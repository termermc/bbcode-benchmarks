<?php

// The PHP libraries to benchmark. Each function sets a library up and returns one that renders a post to HTML. Where a
// library comes with tags, those are used. Where it leaves them to its users, they are like the other libraries'.

declare(strict_types=1);

use Thunder\Shortcode\EventContainer\EventContainer;
use Thunder\Shortcode\EventHandler\FilterRawEventHandler;
use Thunder\Shortcode\Events;
use Thunder\Shortcode\HandlerContainer\HandlerContainer;
use Thunder\Shortcode\Parser\RegularParser;
use Thunder\Shortcode\Processor\Processor;
use Thunder\Shortcode\Shortcode\ShortcodeInterface;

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

	'jbbcode/jbbcode' => function (): Closure {
		$parser = new JBBCode\Parser();
		$parser->addCodeDefinitionSet(new JBBCode\DefaultCodeDefinitionSet());
		return fn(string $src): string => $parser->parse($src)->getAsHtml();
	},

	'genert/bbcode' => function (): Closure {
		$bbcode = new Genert\BBCode\BBCode();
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

	'golonka/bbcodeparser' => function (): Closure {
		$bbcode = new Golonka\BBCode\BBCodeParser();
		return fn(string $src): string => $bbcode->parse($src);
	},
];
