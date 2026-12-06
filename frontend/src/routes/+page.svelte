<script lang="ts">
	import TitleCard from '$lib/components/TitleCard.svelte';
	import { titlesApi, metaApi } from '$lib/api';
	import { TYPES, ALL_CATEGORIES, STATUSES, typeLabel, categoryLabel } from '$lib/constants';
	import Search from 'lucide-svelte/icons/search';
	import Grid from 'lucide-svelte/icons/layout-grid';
	import List from 'lucide-svelte/icons/list';
	import Sliders from 'lucide-svelte/icons/sliders-horizontal';
	import Plus from 'lucide-svelte/icons/plus';
	import X from 'lucide-svelte/icons/x';
	import BookOpen from 'lucide-svelte/icons/book-open';
	import { onMount } from 'svelte';

	let titles = $state<any[]>([]);
	let loading = $state(true);
	let view = $state<'grid' | 'list'>('grid');
	let showFilters = $state(false);

	let sort = $state('created');
	let typeFilter = $state('');
	let catFilter = $state('');
	let statusFilter = $state('');
	let tagFilter = $state('');
	let search = $state('');
	let allTags = $state<string[]>([]);

	let debounce: any;

	onMount(async () => {
		allTags = (await metaApi.allTags()) || [];
		await load();
	});

	async function load() {
		loading = true;
		try {
			titles = (await titlesApi.list({
				sort,
				type: typeFilter,
				category: catFilter,
				status: statusFilter,
				search,
				tags: tagFilter ? [tagFilter] : []
			})) || [];
		} catch (e) {
			console.error(e);
			titles = [];
		}
		loading = false;
	}

	function onSearch(v: string) {
		search = v;
		clearTimeout(debounce);
		debounce = setTimeout(load, 250);
	}

	function setSort(v: string) {
		sort = v;
		load();
	}
	function setFilter(key: 'type' | 'cat' | 'status' | 'tag', v: string) {
		if (key === 'type') typeFilter = v;
		if (key === 'cat') catFilter = v;
		if (key === 'status') statusFilter = v;
		if (key === 'tag') tagFilter = v;
		load();
	}

	function resetFilters() {
		typeFilter = '';
		catFilter = '';
		statusFilter = '';
		tagFilter = '';
		load();
	}

	function plural(n: number, forms: [string, string, string]): string {
		const mod10 = n % 10;
		const mod100 = n % 100;
		if (mod10 === 1 && mod100 !== 11) return forms[0];
		if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return forms[1];
		return forms[2];
	}

	const activeFilterCount = $derived([typeFilter, catFilter, statusFilter, tagFilter].filter(Boolean).length);
	const countLabel = $derived(`${titles.length} ${plural(titles.length, ['тайтл', 'тайтла', 'тайтлов'])}`);

	const sortOptions = [
		{ id: 'created', label: 'По добавлению' },
		{ id: 'updated', label: 'По обновлению' },
		{ id: 'title', label: 'По алфавиту' },
		{ id: 'score', label: 'По оценке' }
	];
</script>

<div class="page">
	<header class="topbar">
		<div class="title-block">
			<h1>Каталог</h1>
			<div class="count">{countLabel}</div>
		</div>
	</header>

	<div class="toolbar">
		<div class="search-box">
			<Search size={16} />
			<input
				class="search-input"
				placeholder="Поиск по названию или автору…"
				value={search}
				oninput={(e) => onSearch(e.currentTarget.value)}
			/>
			{#if search}
				<button class="search-clear" onclick={() => onSearch('')} title="Очистить поиск">
					<X size={14} />
				</button>
			{/if}
		</div>
		<select class="select sort" value={sort} onchange={(e) => setSort(e.currentTarget.value)}>
			{#each sortOptions as o}
				<option value={o.id}>{o.label}</option>
			{/each}
		</select>
		<button class="btn filter-toggle" class:active={showFilters} onclick={() => (showFilters = !showFilters)} title="Фильтры">
			<Sliders size={16} />
			<span>Фильтры</span>
			{#if activeFilterCount > 0}
				<span class="filter-count">{activeFilterCount}</span>
			{/if}
		</button>
		<div class="view-toggle">
			<button class="btn btn-icon" class:active={view === 'grid'} onclick={() => (view = 'grid')} title="Сетка">
				<Grid size={16} />
			</button>
			<button class="btn btn-icon" class:active={view === 'list'} onclick={() => (view = 'list')} title="Список">
				<List size={16} />
			</button>
		</div>
	</div>

	{#if showFilters}
		<div class="filters">
			<div class="filters-head">
				<span class="filters-title">Фильтры</span>
				{#if activeFilterCount > 0}
					<button class="reset-filters" onclick={resetFilters}>Сбросить</button>
				{/if}
			</div>
			<div class="filter-group">
				<span class="label">Тип</span>
				<div class="chips">
					<button class="chip" class:active={typeFilter === ''} onclick={() => setFilter('type', '')}>Все</button>
					{#each TYPES as t}
						<button class="chip" class:active={typeFilter === t.id} onclick={() => setFilter('type', t.id)}>
							{t.label}
						</button>
					{/each}
				</div>
			</div>
			<div class="filter-group">
				<span class="label">Категория</span>
				<div class="chips">
					<button class="chip" class:active={catFilter === ''} onclick={() => setFilter('cat', '')}>Все</button>
					{#each ALL_CATEGORIES as c}
						<button class="chip" class:active={catFilter === c.id} onclick={() => setFilter('cat', c.id)}>
							{c.label}
						</button>
					{/each}
				</div>
			</div>
			<div class="filter-group">
				<span class="label">Мой статус</span>
				<div class="chips">
					<button class="chip" class:active={statusFilter === ''} onclick={() => setFilter('status', '')}>Все</button>
					{#each STATUSES as s}
						<button class="chip" class:active={statusFilter === s.id} onclick={() => setFilter('status', s.id)}>
							{s.label}
						</button>
					{/each}
				</div>
			</div>
			{#if allTags.length > 0}
				<div class="filter-group">
					<span class="label">Тег</span>
					<div class="chips">
						<button class="chip" class:active={tagFilter === ''} onclick={() => setFilter('tag', '')}>Все</button>
						{#each allTags as t}
							<button class="chip" class:active={tagFilter === t} onclick={() => setFilter('tag', t)}>{t}</button>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}

	{#if loading}
		<div class="grid">
			{#each Array(12) as _}
				<div class="skeleton-card">
					<div class="sk-poster"></div>
					<div class="sk-line"></div>
					<div class="sk-line short"></div>
				</div>
			{/each}
		</div>
	{:else if titles.length === 0}
		<div class="empty">
			<div class="empty-icon"><BookOpen size={26} /></div>
			<h2>Пока пусто</h2>
			<p>Добавьте свой первый тайтл — книгу, мангу, фильм или сериал.</p>
			<a href="/add" class="btn btn-primary">
				<Plus size={16} />
				<span>Добавить тайтл</span>
			</a>
		</div>
	{:else if view === 'grid'}
		<div class="grid">
			{#each titles as t (t.id)}
				<TitleCard title={t} view="grid" />
			{/each}
		</div>
	{:else}
		<div class="list-view">
			{#each titles as t (t.id)}
				<TitleCard title={t} view="list" />
			{/each}
		</div>
	{/if}
</div>

<style>
	.page {
		max-width: 1520px;
		margin: 0 auto;
	}
	.topbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		margin-bottom: 24px;
	}
	.title-block {
		min-width: 0;
	}
	h1 {
		font-size: 30px;
		font-weight: 700;
		line-height: 1.15;
	}
	.count {
		color: var(--text-dim);
		font-size: 13px;
		margin-top: 4px;
	}

	.toolbar {
		display: flex;
		gap: 10px;
		margin-bottom: 18px;
		flex-wrap: wrap;
	}
	.search-box {
		flex: 1;
		min-width: 220px;
		min-height: 42px;
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 0 12px;
		background: var(--bg-elev);
		border: 1px solid var(--border);
		border-radius: var(--radius-sm);
		color: var(--text-dim);
		transition: border-color 0.15s ease, box-shadow 0.15s ease;
	}
	.search-box:focus-within {
		border-color: var(--accent);
		box-shadow: var(--ring);
	}
	.search-input {
		flex: 1;
		background: none;
		border: none;
		padding: 0;
		color: var(--text);
		font-size: 14px;
	}
	.search-input:focus {
		outline: none;
	}
	.search-clear {
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		border-radius: 50%;
		color: var(--text-faint);
	}
	.search-clear:hover {
		background: var(--bg-elev-2);
		color: var(--text);
	}
	.sort {
		width: auto;
		min-width: 160px;
	}
	.filter-toggle {
		gap: 7px;
	}
	.filter-toggle.active {
		background: var(--accent-soft);
		color: var(--accent-strong);
	}
	.filter-count {
		display: inline-grid;
		place-items: center;
		min-width: 18px;
		height: 18px;
		padding: 0 5px;
		border-radius: 99px;
		background: var(--accent);
		color: var(--accent-contrast);
		font-size: 10px;
		font-weight: 700;
	}
	.view-toggle {
		display: flex;
		gap: 2px;
		background: var(--bg-elev);
		border: 1px solid var(--border);
		border-radius: var(--radius-sm);
		padding: 2px;
	}
	.view-toggle .btn-icon {
		height: 34px;
		width: 34px;
		min-height: 34px;
		background: none;
	}
	.view-toggle .btn-icon.active {
		background: var(--bg-elev-2);
		color: var(--accent-strong);
	}

	.filters {
		background: var(--bg-elev);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		padding: 16px 18px;
		margin-bottom: 20px;
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.filters-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.filters-title {
		font-size: 13px;
		font-weight: 700;
	}
	.reset-filters {
		font-size: 12px;
		font-weight: 600;
		color: var(--accent-strong);
	}
	.reset-filters:hover {
		text-decoration: underline;
	}
	.filter-group {
		display: flex;
		flex-direction: column;
		gap: 7px;
	}
	.chips {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
	}
	.chip {
		padding: 5px 12px;
		border-radius: 99px;
		border: 1px solid var(--border);
		font-size: 12px;
		background: transparent;
		color: var(--text-dim);
		transition: background 0.12s, color 0.12s, border-color 0.12s;
	}
	.chip:hover {
		color: var(--text);
		border-color: var(--text-faint);
	}
	.chip.active {
		background: var(--accent-soft);
		border-color: transparent;
		color: var(--accent-strong);
		font-weight: 600;
	}

	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(158px, 1fr));
		gap: 26px 18px;
	}
	.list-view {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.empty {
		max-width: 460px;
		margin: 0 auto;
		text-align: center;
		padding: 80px 20px;
		color: var(--text-dim);
	}
	.empty-icon {
		width: 56px;
		height: 56px;
		border-radius: 16px;
		display: grid;
		place-items: center;
		margin: 0 auto 16px;
		background: var(--accent-soft);
		color: var(--accent-strong);
	}
	.empty h2 {
		color: var(--text);
		font-size: 20px;
		margin-bottom: 8px;
	}
	.empty p {
		margin-bottom: 22px;
		font-size: 14px;
		line-height: 1.6;
	}

	.skeleton-card {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.sk-poster {
		aspect-ratio: 2 / 3;
		border-radius: var(--radius);
		background: linear-gradient(
			100deg,
			var(--bg-elev) 30%,
			var(--bg-elev-2) 50%,
			var(--bg-elev) 70%
		);
		background-size: 200% 100%;
		animation: shimmer 1.4s infinite linear;
	}
	.sk-line {
		width: 90%;
		height: 12px;
		border-radius: 6px;
		background: var(--bg-elev-2);
	}
	.sk-line.short {
		width: 55%;
	}
	@keyframes shimmer {
		to {
			background-position: -200% 0;
		}
	}

	@media (max-width: 640px) {
		h1 {
			font-size: 24px;
		}
		.topbar {
			align-items: flex-start;
		}
		.grid {
			grid-template-columns: repeat(auto-fill, minmax(128px, 1fr));
			gap: 18px 12px;
		}
		.sort {
			min-width: 140px;
		}
		.filter-toggle span:not(.filter-count) {
			display: none;
		}
	}
</style>
