<script lang="ts">
	import type { Title } from '../../app.d';
	import { displayName, statusLabel, statusColor, progressForType, releaseStatusLabel, releaseStatusColor } from '../constants';
	import { coverApi } from '../api';
	import { onMount } from 'svelte';

	let { title, view = 'grid' }: { title: Title; view?: 'grid' | 'list' } = $props();

	let coverUrl = $state('');
	let loaded = $state(false);

	onMount(async () => {
		if (title.cover) {
			coverUrl = await coverApi.dataURL(title.cover);
		}
		loaded = true;
	});

	const progressText = (t: Title): string => {
		const fields = progressForType(t.type);
		const parts: string[] = [];
		for (const f of fields) {
			const v = (t.progress as any)[f.id] as number;
			if (v > 0) parts.push(`${v} ${f.label.toLowerCase()}`);
		}
		return parts.slice(0, 2).join(' · ');
	};
</script>

<a href="/title/{title.id}" class="card {view}">
	{#if view === 'grid'}
		<div class="poster">
			{#if coverUrl}
				<img src={coverUrl} alt="" />
			{:else if loaded}
				<div class="poster-placeholder">{displayName(title.names)[0]}</div>
			{/if}
			{#if title.releaseStatus}
				<span class="release-badge" style="background:{releaseStatusColor(title.releaseStatus)}e6">
					{releaseStatusLabel(title.releaseStatus)}
				</span>
			{/if}
			<span class="status-dot" style="background:{statusColor(title.status)}"></span>
		</div>
		<div class="info">
			<div class="title-text">{displayName(title.names)}</div>
			<div class="meta">
				{#if title.score > 0}
					<span class="score">★ {title.score.toFixed(1)}</span>
				{/if}
				{#if progressText(title)}
					<span class="prog">{progressText(title)}</span>
				{/if}
			</div>
		</div>
	{:else}
		<div class="poster-mini">
			{#if coverUrl}
				<img src={coverUrl} alt="" />
			{:else if loaded}
				<div class="poster-placeholder sm">{displayName(title.names)[0]}</div>
			{/if}
		</div>
		<div class="list-info">
			<div class="title-text">{displayName(title.names)}</div>
			<div class="meta">
				<span class="badge-sm" style="background:{statusColor(title.status)}22;color:{statusColor(title.status)}">
					{statusLabel(title.status)}
				</span>
				{#if title.releaseStatus}
					<span class="badge-sm" style="background:{releaseStatusColor(title.releaseStatus)}22;color:{releaseStatusColor(title.releaseStatus)}">
						{releaseStatusLabel(title.releaseStatus)}
					</span>
				{/if}
				{#if title.score > 0}<span class="score">★ {title.score.toFixed(1)}</span>{/if}
				{#if progressText(title)}<span class="prog">{progressText(title)}</span>{/if}
			</div>
		</div>
	{/if}
</a>

<style>
	.card {
		display: flex;
		flex-direction: column;
		text-decoration: none;
		color: inherit;
		transition: transform 0.18s ease;
	}
	.card.grid:hover {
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
		position: relative;
	}
	.poster img,
	.poster-mini img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.poster img {
		transition: transform 0.35s ease;
	}
	.card.grid:hover .poster img {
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
	.poster-placeholder.sm {
		font-size: 20px;
	}
	.status-dot {
		position: absolute;
		top: 9px;
		right: 9px;
		width: 11px;
		height: 11px;
		border-radius: 50%;
		border: 2px solid var(--bg-elev);
		box-shadow: 0 1px 4px rgba(0, 0, 0, 0.25);
	}
	.release-badge {
		position: absolute;
		top: 9px;
		left: 9px;
		padding: 3px 8px;
		border-radius: 99px;
		font-size: 10px;
		font-weight: 700;
		color: #fff;
		text-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
		box-shadow: 0 1px 4px rgba(0, 0, 0, 0.2);
	}

	.info {
		padding: 10px 2px 0;
	}
	.title-text {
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
	.meta {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-top: 5px;
		font-size: 12px;
		color: var(--text-dim);
		flex-wrap: wrap;
	}
	.score {
		color: var(--accent-strong);
		font-weight: 700;
	}

	.card.list {
		flex-direction: row;
		align-items: center;
		gap: 14px;
		padding: 10px 12px;
		border-radius: var(--radius-sm);
		background: var(--bg-elev);
		border: 1px solid var(--border);
		transition: background 0.15s ease, border-color 0.15s ease;
	}
	.card.list:hover {
		background: var(--surface-hover);
		border-color: var(--text-faint);
	}
	.poster-mini {
		width: 44px;
		height: 62px;
		border-radius: 8px;
		overflow: hidden;
		flex-shrink: 0;
		background: var(--bg-elev-2);
	}
	.list-info {
		flex: 1;
		min-width: 0;
	}
	.badge-sm {
		padding: 2px 8px;
		border-radius: 99px;
		font-size: 10px;
		font-weight: 600;
	}
</style>
