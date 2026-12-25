export type InlineToken =
	| { type: 'text'; text: string }
	| { type: 'strong'; text: string }
	| { type: 'em'; text: string }
	| { type: 'code'; text: string }
	| { type: 'link'; text: string; href: string };

export type MarkdownBlock =
	| { type: 'heading'; level: 1 | 2 | 3; tokens: InlineToken[] }
	| { type: 'paragraph'; tokens: InlineToken[] }
	| { type: 'ul'; items: InlineToken[][] }
	| { type: 'ol'; items: InlineToken[][] }
	| { type: 'blockquote'; tokens: InlineToken[] }
	| { type: 'code'; lang: string; code: string }
	| { type: 'hr' };

function isSafeHref(raw: string): boolean {
	const trimmed = raw.trim();
	return (
		trimmed.startsWith('/') ||
		trimmed.startsWith('https://') ||
		trimmed.startsWith('http://') ||
		trimmed.startsWith('#')
	);
}

export function parseInline(input: string): InlineToken[] {
	const tokens: InlineToken[] = [];
	// Order matters: inline code, markdown links, bold (**), italic (*)
	const pattern =
		/(`[^`\n]+`)|(\[([^\]\n]+)\]\(([^)\s]+)\))|(\*\*([^*\n]+)\*\*)|(\*([^*\n]+)\*)/g;

	let lastIndex = 0;
	let match: RegExpExecArray | null;

	while ((match = pattern.exec(input)) !== null) {
		if (match.index > lastIndex) {
			tokens.push({ type: 'text', text: input.slice(lastIndex, match.index) });
		}

		if (match[1]) {
			tokens.push({ type: 'code', text: match[1].slice(1, -1) });
		} else if (match[2]) {
			const label = match[3];
			const href = match[4];
			if (isSafeHref(href)) {
				tokens.push({ type: 'link', text: label, href });
			} else {
				tokens.push({ type: 'text', text: label });
			}
		} else if (match[5]) {
			tokens.push({ type: 'strong', text: match[6] });
		} else if (match[7]) {
			tokens.push({ type: 'em', text: match[8] });
		}

		lastIndex = pattern.lastIndex;
	}

	if (lastIndex < input.length) {
		tokens.push({ type: 'text', text: input.slice(lastIndex) });
	}

	return tokens.length > 0 ? tokens : [{ type: 'text', text: input }];
}

export function parseMarkdown(source: string): MarkdownBlock[] {
	const normalized = source.replace(/\r\n/g, '\n');
	const lines = normalized.split('\n');
	const blocks: MarkdownBlock[] = [];

	let i = 0;
	while (i < lines.length) {
		const rawLine = lines[i];
		const trimmed = rawLine.trim();

		if (!trimmed) {
			i++;
			continue;
		}

		// Fenced code block
		if (trimmed.startsWith('```')) {
			const lang = trimmed.slice(3).trim();
			const codeLines: string[] = [];
			i++;
			while (i < lines.length && !lines[i].trim().startsWith('```')) {
				codeLines.push(lines[i]);
				i++;
			}
			if (i < lines.length) i++; // consume closing ```
			blocks.push({ type: 'code', lang, code: codeLines.join('\n') });
			continue;
		}

		// Horizontal rule
		if (/^(-{3,}|\*{3,}|_{3,})$/.test(trimmed)) {
			blocks.push({ type: 'hr' });
			i++;
			continue;
		}

		// Heading (#, ##, ###)
		const headingMatch = /^(#{1,3})\s+(.+)$/.exec(trimmed);
		if (headingMatch) {
			const level = Math.min(3, headingMatch[1].length) as 1 | 2 | 3;
			blocks.push({ type: 'heading', level, tokens: parseInline(headingMatch[2]) });
			i++;
			continue;
		}

		// Blockquote
		if (trimmed.startsWith('>')) {
			const quoteLines: string[] = [];
			while (i < lines.length && lines[i].trim().startsWith('>')) {
				quoteLines.push(lines[i].trim().replace(/^>\s?/, ''));
				i++;
			}
			blocks.push({ type: 'blockquote', tokens: parseInline(quoteLines.join(' ')) });
			continue;
		}

		// Unordered list
		if (/^[-*•]\s+/.test(trimmed)) {
			const items: InlineToken[][] = [];
			while (i < lines.length && /^[-*•]\s+/.test(lines[i].trim())) {
				const itemText = lines[i].trim().replace(/^[-*•]\s+/, '');
				items.push(parseInline(itemText));
				i++;
			}
			blocks.push({ type: 'ul', items });
			continue;
		}

		// Ordered list
		if (/^\d+[.)]\s+/.test(trimmed)) {
			const items: InlineToken[][] = [];
			while (i < lines.length && /^\d+[.)]\s+/.test(lines[i].trim())) {
				const itemText = lines[i].trim().replace(/^\d+[.)]\s+/, '');
				items.push(parseInline(itemText));
				i++;
			}
			blocks.push({ type: 'ol', items });
			continue;
		}

		// Paragraph (collect consecutive plain lines)
		const paraLines: string[] = [];
		while (
			i < lines.length &&
			lines[i].trim() !== '' &&
			!lines[i].trim().startsWith('```') &&
			!/^(#{1,3})\s+/.test(lines[i].trim()) &&
			!lines[i].trim().startsWith('>') &&
			!/^[-*•]\s+/.test(lines[i].trim()) &&
			!/^\d+[.)]\s+/.test(lines[i].trim()) &&
			!/^(-{3,}|\*{3,}|_{3,})$/.test(lines[i].trim())
		) {
			paraLines.push(lines[i].trim());
			i++;
		}
		if (paraLines.length > 0) {
			blocks.push({ type: 'paragraph', tokens: parseInline(paraLines.join(' ')) });
		}
	}

	return blocks;
}
