<script lang="ts">
	import CharacterCard from '$lib/components/CharacterCard.svelte';
	import { charactersApi } from '$lib/api';
	import Plus from 'lucide-svelte/icons/plus';
	import Users from 'lucide-svelte/icons/users';
	import { onMount } from 'svelte';

	let characters = $state<any[]>([]);
	let loading = $state(true);
	let sort = $state('created');

	let debounce: any;

	onMount(load);

	async function load() {
		loading = true;
		try {
			characters = (await charactersApi.list(sort)) || [];
		} catch (e) {
			console.error(e);
			characters = [];
		}
		loading = false;
	}

	function setSort(v: string) {
		sort = v;
		load();
	}

	const sortOptions = [
		{ id: 'created', label: 'По добавлению' },
		{ id: 'updated', label: 'По обновлению' },
		{ id: 'name', label: 'По алфавиту' }
	];

	function countLabel(n: number): string {
		const m10 = n % 10;
		const m100 = n % 100;
		if (m10 === 1 && m100 !== 11) return `${n} персонаж`;
		if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return `${n} персонажа`;
		return `${n} персонажей`;
	}
</script>

<div class="page">
	<div class="topbar">
		<h1>Персонажи</h1>
		<div class="count">{countLabel(characters.length)}</div>
	</div>

	<div class="toolbar">
		<select class="select sort" value={sort} onchange={(e) => setSort(e.currentTarget.value)}>
			{#each sortOptions as o}
				<option value={o.id}>{o.label}</option>
			{/each}
		</select>
		<a href="/character/add" class="btn btn-primary">
			<Plus size={16} />
			Добавить персонажа
		</a>
	</div>

	{#if loading}
		<div class="empty">Загрузка…</div>
	{:else if characters.length === 0}
		<div class="empty">
			<div class="empty-icon"><Users size={26} /></div>
			<h2>Персонажей пока нет</h2>
			<p>Создайте первого персонажа и привяжите его к тайтлам.</p>
			<a href="/character/add" class="btn btn-primary">Добавить персонажа</a>
		</div>
	{:else}
		<div class="grid">
			{#each characters as c (c.id)}
				<CharacterCard character={c} />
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
		align-items: baseline;
		gap: 12px;
		margin-bottom: 20px;
	}
	h1 {
		font-size: 30px;
		font-weight: 700;
		line-height: 1.15;
	}
	.count {
		color: var(--text-dim);
		font-size: 13px;
	}
	.toolbar {
		display: flex;
		gap: 8px;
		margin-bottom: 20px;
		justify-content: space-between;
		align-items: center;
		flex-wrap: wrap;
	}
	.sort {
		width: auto;
		min-width: 150px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(158px, 1fr));
		gap: 26px 18px;
	}
	.empty {
		text-align: center;
		padding: 70px 20px;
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
		margin-bottom: 20px;
	}

	@media (max-width: 640px) {
		h1 {
			font-size: 24px;
		}
		.grid {
			grid-template-columns: repeat(auto-fill, minmax(128px, 1fr));
			gap: 18px 12px;
		}
	}
</style>
