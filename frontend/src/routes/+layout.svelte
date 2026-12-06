<script lang="ts">
	import '../app.css';
	import { page } from '$app/stores';
	import Library from 'lucide-svelte/icons/library';
	import BookOpen from 'lucide-svelte/icons/book-open';
	import Users from 'lucide-svelte/icons/users';
	import Building2 from 'lucide-svelte/icons/building-2';
	import PenTool from 'lucide-svelte/icons/pen-tool';
	import Plus from 'lucide-svelte/icons/plus';
	import Settings from 'lucide-svelte/icons/settings';
	import Sun from 'lucide-svelte/icons/sun';
	import Moon from 'lucide-svelte/icons/moon';
	import { onMount } from 'svelte';

	let { children } = $props();

	let theme = $state<'dark' | 'light'>('dark');
	let mobileNav = false;

	onMount(() => {
		theme = (localStorage.getItem('theme') as 'dark' | 'light') || 'dark';
	});

	const navItems = [
		{ href: '/', label: 'Каталог', icon: BookOpen },
		{ href: '/shelf', label: 'Полка', icon: Library },
		{ href: '/characters', label: 'Персонажи', icon: Users },
		{ href: '/studios', label: 'Студии', icon: Building2 },
		{ href: '/people', label: 'Деятели', icon: PenTool },
	];

	function isActive(href: string, path: string): boolean {
		if (href === '/') return path === '/' || path.startsWith('/title');
		if (href === '/characters') return path === '/characters' || path.startsWith('/character/');
		if (href === '/studios') return path === '/studios' || path.startsWith('/studio/');
		if (href === '/people') return path === '/people' || path.startsWith('/person/');
		return path.startsWith(href);
	}

	function toggleTheme() {
		theme = theme === 'dark' ? 'light' : 'dark';
		localStorage.setItem('theme', theme);
		document.documentElement.setAttribute('data-theme', theme);
	}
</script>

<div class="app-shell">
	<aside class="sidebar">
		<a href="/" class="brand" aria-label="Pergamon — каталог">
			<span class="brand-mark"><Library size={20} /></span>
			<span class="brand-copy">
				<strong>Pergamon</strong>
				<small>Медиатека</small>
			</span>
		</a>
		<nav class="nav-main" aria-label="Основная навигация">
			{#each navItems as item}
				<a
					href={item.href}
					class:active={isActive(item.href, $page.url.pathname)}
				>
					<item.icon size={18} />
					<span>{item.label}</span>
				</a>
			{/each}
		</nav>
		<a href="/add" class="btn btn-primary add-button">
			<Plus size={17} />
			<span>Добавить тайтл</span>
		</a>
		<div class="sidebar-footer">
			<nav class="nav-secondary" aria-label="Дополнительная навигация">
				<a href="/settings" class:active={$page.url.pathname.startsWith('/settings')}>
					<Settings size={18} />
					<span>Настройки</span>
				</a>
			</nav>
			<button class="theme-toggle" onclick={toggleTheme} title="Сменить тему">
				{#if theme === 'dark'}
					<Sun size={17} />
					<span>Светлая тема</span>
				{:else}
					<Moon size={17} />
					<span>Тёмная тема</span>
				{/if}
			</button>
			<div class="version">v1.2.0</div>
		</div>
	</aside>

	<nav class="mobile-nav">
		{#each [...navItems, { href: '/add', label: 'Добавить', icon: Plus }, { href: '/settings', label: 'Настройки', icon: Settings }] as item}
			<a
				href={item.href}
				class:active={isActive(item.href, $page.url.pathname)}
			>
				<item.icon size={20} />
				<span>{item.label}</span>
			</a>
		{/each}
	</nav>

	<main>
		{@render children()}
	</main>
</div>

<style>
	.app-shell {
		display: flex;
		min-height: 100vh;
	}

	.sidebar {
		width: 236px;
		background: var(--bg-elev);
		border-right: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		padding: 22px 14px 16px;
		position: sticky;
		top: 0;
		height: 100vh;
		flex-shrink: 0;
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 11px;
		padding: 0 10px 24px;
		color: var(--text);
	}

	.brand-mark {
		width: 36px;
		height: 36px;
		border-radius: 11px;
		display: grid;
		place-items: center;
		background: var(--accent-soft);
		color: var(--accent-strong);
		flex-shrink: 0;
	}

	.brand-copy {
		display: flex;
		flex-direction: column;
		gap: 1px;
	}

	.brand-copy strong {
		font-size: 16px;
		font-weight: 700;
		letter-spacing: -0.02em;
	}

	.brand-copy small {
		font-size: 11px;
		color: var(--text-faint);
	}

	.nav-main,
	.nav-secondary {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}

	.nav-main {
		flex: none;
	}

	.nav-main a,
	.nav-secondary a {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 12px;
		border-radius: 9px;
		color: var(--text-dim);
		font-size: 14px;
		font-weight: 500;
		position: relative;
		transition: background 0.15s, color 0.15s;
	}

	.nav-main a:hover,
	.nav-secondary a:hover {
		background: var(--surface-hover);
		color: var(--text);
	}

	.nav-main a.active,
	.nav-secondary a.active {
		background: var(--bg-elev-2);
		color: var(--text);
		font-weight: 600;
	}

	.nav-main a.active::before,
	.nav-secondary a.active::before {
		content: '';
		position: absolute;
		left: 0;
		top: 50%;
		width: 3px;
		height: 18px;
		border-radius: 0 3px 3px 0;
		background: var(--accent);
		transform: translateY(-50%);
	}

	.add-button {
		width: 100%;
		min-height: 40px;
		margin: 18px 0;
	}

	.sidebar-footer {
		border-top: 1px solid var(--border);
		padding-top: 12px;
		margin-top: auto;
	}

	.theme-toggle {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 13px;
		padding: 10px 12px;
		text-align: left;
		color: var(--text-dim);
		border-radius: var(--radius-sm);
		transition: background 0.15s, color 0.15s;
	}
	.theme-toggle:hover {
		background: var(--surface-hover);
		color: var(--text);
	}

	.version {
		font-size: 10.5px;
		color: var(--text-faint);
		padding: 8px 12px 0;
	}

	.mobile-nav {
		display: none;
	}

	main {
		flex: 1;
		min-width: 0;
		padding: 30px 40px 120px;
		max-width: 100%;
	}

	@media (max-width: 1100px) {
		main {
			padding: 26px 24px 100px;
		}
	}

	@media (max-width: 768px) {
		.sidebar {
			display: none;
		}
		.mobile-nav {
			display: flex;
			position: fixed;
			bottom: 0;
			left: 0;
			right: 0;
			background: var(--bg-elev);
			border-top: 1px solid var(--border);
			z-index: 100;
			padding: 5px 4px calc(5px + env(safe-area-inset-bottom));
			justify-content: space-around;
			overflow-x: auto;
		}
		.mobile-nav a {
			display: flex;
			flex: 1 1 0;
			min-width: 0;
			flex-direction: column;
			align-items: center;
			gap: 3px;
			padding: 6px 2px;
			font-size: 9px;
			color: var(--text-dim);
			border-radius: var(--radius-sm);
			transition: color 0.15s, background 0.15s;
		}
		.mobile-nav a span {
			max-width: 100%;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.mobile-nav a.active {
			color: var(--accent-strong);
			background: var(--accent-soft);
		}
		main {
			padding: 20px 16px;
			padding-bottom: calc(78px + env(safe-area-inset-bottom));
		}
	}
</style>
