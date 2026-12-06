<script lang="ts">
	import type { Character } from '../../app.d';
	import { displayName } from '../constants';
	import { coverApi } from '../api';
	import { onMount } from 'svelte';

	let { character }: { character: Character } = $props();

	let imgUrl = $state('');
	let loaded = $state(false);

	onMount(async () => {
		if (character.mainImage) {
			imgUrl = await coverApi.dataURL(character.mainImage);
		}
		loaded = true;
	});
</script>

<a href="/character/{character.id}" class="card">
	<div class="poster">
		{#if imgUrl}
			<img src={imgUrl} alt="" />
		{:else if loaded}
			<div class="poster-placeholder">{displayName(character.names)[0]}</div>
		{/if}
	</div>
	<div class="info">
		<div class="name">{displayName(character.names)}</div>
		{#if character.age}
			<div class="age">{character.age}</div>
		{/if}
	</div>
</a>

<style>
	.card {
		display: flex;
		flex-direction: column;
		text-decoration: none;
		color: inherit;
		transition: transform 0.18s ease;
	}
	.card:hover {
		transform: translateY(-2px);
	}
	.poster {
		width: 100%;
		aspect-ratio: 2 / 3;
		border-radius: var(--radius);
		overflow: hidden;
		background: var(--bg-elev);
		border: 1px solid var(--border);
		box-shadow: var(--shadow);
	}
	.poster img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		transition: transform 0.35s ease;
	}
	.card:hover .poster img {
		transform: scale(1.025);
	}
	.poster-placeholder {
		width: 100%;
		height: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 40px;
		font-weight: 800;
		background: linear-gradient(135deg, var(--accent-soft), var(--bg-elev-2));
		color: var(--accent-strong);
	}
	.info {
		padding: 10px 2px 0;
	}
	.name {
		font-size: 14px;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		line-height: 1.35;
	}
	.age {
		font-size: 12px;
		color: var(--text-dim);
		margin-top: 4px;
	}
</style>
