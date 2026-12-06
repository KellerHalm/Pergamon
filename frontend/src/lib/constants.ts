export const READ_CATEGORIES = [
	{ id: 'book', label: 'Книга' },
	{ id: 'manga', label: 'Манга' },
	{ id: 'comic', label: 'Комикс' },
	{ id: 'novel', label: 'Ранобэ' }
];

export const WATCH_CATEGORIES = [
	{ id: 'movie', label: 'Фильм' },
	{ id: 'series', label: 'Сериал' },
	{ id: 'anime', label: 'Аниме' },
	{ id: 'cartoon', label: 'Мультфильм' }
];

export const ALL_CATEGORIES = [...READ_CATEGORIES, ...WATCH_CATEGORIES];

export const TYPES = [
	{ id: 'read', label: 'Читать' },
	{ id: 'watch', label: 'Смотреть' }
];

export const STATUSES = [
	{ id: 'planned', label: 'Запланировано', color: '#5b82b8' },
	{ id: 'progress', label: 'В процессе', color: '#b07d2b' },
	{ id: 'done', label: 'Завершено', color: '#4f8a5b' },
	{ id: 'paused', label: 'Отложено', color: '#8a877e' },
	{ id: 'dropped', label: 'Брошено', color: '#b24a44' }
];

export const RELEASE_STATUSES = [
	{ id: 'announced', label: 'Анонс', color: '#7a6a9e' },
	{ id: 'ongoing', label: 'Онгоинг', color: '#3d8a80' },
	{ id: 'finished', label: 'Закончен', color: '#4f8a5b' },
	{ id: 'hiatus', label: 'Заморожен', color: '#b07d2b' },
	{ id: 'cancelled', label: 'Отменён', color: '#b24a44' }
];

export const NAME_KINDS = [
	{ id: 'original', label: 'Оригинальное' },
	{ id: 'english', label: 'Английское' },
	{ id: 'russian', label: 'Русское' },
	{ id: 'alt', label: 'Альтернативное' }
];

export const GENDERS = [
	{ id: '', label: 'Не указано' },
	{ id: 'male', label: 'Мужской' },
	{ id: 'female', label: 'Женский' }
];

export const CREATOR_ROLES = [
	{ id: 'author', label: 'Автор' },
	{ id: 'artist', label: 'Художник' },
	{ id: 'director', label: 'Режиссёр' },
	{ id: 'studio', label: 'Студия' }
];

export const PEOPLE_ROLES = CREATOR_ROLES.filter((r) => r.id !== 'studio');

export const READ_PROGRESS = [
	{ id: 'volumes', label: 'Тома' },
	{ id: 'chapters', label: 'Главы' },
	{ id: 'pages', label: 'Страницы' }
];

export const WATCH_PROGRESS = [
	{ id: 'seasons', label: 'Сезоны' },
	{ id: 'episodes', label: 'Серии' },
	{ id: 'minutes', label: 'Минуты' }
];

export const ACCENTS = ['#a94f2f', '#b07d2b', '#7d7a33', '#2f7d72', '#3b6ea8', '#6b4f8a', '#a8455a', '#4a4a48'];

export function categoryLabel(id: string): string {
	return ALL_CATEGORIES.find((c) => c.id === id)?.label || id;
}

export function statusLabel(id: string): string {
	return STATUSES.find((s) => s.id === id)?.label || id;
}

export function releaseStatusLabel(id: string): string {
	return RELEASE_STATUSES.find((s) => s.id === id)?.label || '';
}

export function statusColor(id: string): string {
	return STATUSES.find((s) => s.id === id)?.color || '#8e8e93';
}

export function releaseStatusColor(id: string): string {
	return RELEASE_STATUSES.find((s) => s.id === id)?.color || '#8e8e93';
}

export function typeLabel(id: string): string {
	return TYPES.find((t) => t.id === id)?.label || id;
}

export function genderLabel(id: string): string {
	return GENDERS.find((g) => g.id === id)?.label || '';
}

export function roleLabel(id: string): string {
	return CREATOR_ROLES.find((r) => r.id === id)?.label || id;
}

export function displayName(names: { kind: string; value: string }[]): string {
	if (!names || names.length === 0) return 'Без названия';
	const ru = names.find((n) => n.kind === 'russian');
	const en = names.find((n) => n.kind === 'english');
	const orig = names.find((n) => n.kind === 'original');
	return (ru || en || orig || names[0]).value;
}

export function progressForType(type: string): { id: string; label: string }[] {
	return type === 'watch' ? WATCH_PROGRESS : READ_PROGRESS;
}
