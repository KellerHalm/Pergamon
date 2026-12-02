// Заметки хранят HTML из TipTap. Перед выводом через {@html} оставляем только
// теги, которые генерирует редактор, и безопасные ссылки — на случай, если в
// базу попал HTML из импортированного бэкапа или старой версии приложения.

const ALLOWED_TAGS = new Set([
	'p',
	'br',
	'strong',
	'b',
	'em',
	'i',
	'u',
	's',
	'strike',
	'del',
	'ul',
	'ol',
	'li',
	'blockquote',
	'h1',
	'h2',
	'h3',
	'h4',
	'h5',
	'h6',
	'code',
	'pre',
	'hr',
	'a'
]);

// Такие элементы удаляем вместе с содержимым.
const DROP_TAGS = new Set([
	'script',
	'style',
	'iframe',
	'frame',
	'frameset',
	'object',
	'embed',
	'link',
	'meta',
	'base',
	'form',
	'input',
	'button',
	'textarea',
	'select',
	'option',
	'svg',
	'math',
	'template',
	'noscript'
]);

function isSafeHref(value: string): boolean {
	const href = value.trim().toLowerCase();
	if (!href) return false;
	if (href.startsWith('#') || href.startsWith('/') || href.startsWith('./') || href.startsWith('../')) {
		return true;
	}
	return href.startsWith('http://') || href.startsWith('https://') || href.startsWith('mailto:');
}

function cleanNode(node: Node, parent: Node): void {
	if (node.nodeType === Node.COMMENT_NODE) {
		node.parentNode?.removeChild(node);
		return;
	}
	if (node.nodeType !== Node.ELEMENT_NODE) {
		return;
	}
	const el = node as Element;
	const tag = el.tagName.toLowerCase();

	if (DROP_TAGS.has(tag)) {
		el.remove();
		return;
	}

	if (!ALLOWED_TAGS.has(tag)) {
		// Неизвестный тег разворачиваем: текст и вложенные безопасные теги
		// сохраняются, а сам тег исчезает.
		const children = Array.from(el.childNodes);
		for (const child of children) {
			parent.insertBefore(child, el);
		}
		el.remove();
		for (const child of children) {
			cleanNode(child, parent);
		}
		return;
	}

	for (const attr of Array.from(el.attributes)) {
		const name = attr.name.toLowerCase();
		if (tag === 'a' && name === 'href') {
			if (!isSafeHref(attr.value)) {
				el.removeAttribute(attr.name);
			}
			continue;
		}
		// Убираем style, on* и все прочие атрибуты.
		el.removeAttribute(attr.name);
	}
	if (tag === 'a' && el.hasAttribute('href')) {
		el.setAttribute('rel', 'noopener noreferrer');
	}

	for (const child of Array.from(el.childNodes)) {
		cleanNode(child, el);
	}
}

export function sanitizeHtml(html: string): string {
	if (!html) return '';
	if (typeof DOMParser === 'undefined') return '';
	const doc = new DOMParser().parseFromString(html, 'text/html');
	for (const child of Array.from(doc.body.childNodes)) {
		cleanNode(child, doc.body);
	}
	return doc.body.innerHTML;
}
