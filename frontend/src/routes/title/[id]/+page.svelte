<script lang="ts">
import { page } from '$app/stores';
import { goto } from '$app/navigation';
import { tick } from 'svelte';
	import { titlesApi, coverApi, shelvesApi, charactersApi, studiosApi, peopleApi } from '$lib/api';
	import {
		STATUSES,
		RELEASE_STATUSES,
		READ_CATEGORIES,
		WATCH_CATEGORIES,
		TYPES,
		NAME_KINDS,
		PEOPLE_ROLES,
		READ_PROGRESS,
		WATCH_PROGRESS,
		statusLabel,
		statusColor,
		releaseStatusLabel,
		releaseStatusColor,
		categoryLabel,
		typeLabel,
		progressForType,
		roleLabel,
		displayName
	} from '$lib/constants';
	import type { Title, Shelf, Character, Studio, Person } from '../../../app.d';
	import ArrowLeft from 'lucide-svelte/icons/arrow-left';
	import Trash2 from 'lucide-svelte/icons/trash-2';
	import Plus from 'lucide-svelte/icons/plus';
	import Minus from 'lucide-svelte/icons/minus';
	import Edit from 'lucide-svelte/icons/pencil';
	import NotebookPen from 'lucide-svelte/icons/notebook-pen';
	import X from 'lucide-svelte/icons/x';
	import ChevronLeft from 'lucide-svelte/icons/chevron-left';
	import ChevronRight from 'lucide-svelte/icons/chevron-right';

	let title = $state<Title | null>(null);
	let loading = $state(true);
	let editing = $state(false);
	let coverUrl = $state('');
	let thumbUrls = $state<Record<string, string>>({});
	let lightboxIdx = $state(-1);
	let stripEl = $state<HTMLElement | null>(null);
	let stripCanLeft = $state(false);
	let stripCanRight = $state(false);

	let editTitle = $state<any>(null);
	let shelves = $state<Shelf[]>([]);
	let editShelfId = $state(0);
	let editShelfInitial = $state(0);
	let statusMenu = $state('');
	let relCovers = $state<Record<number, string>>({});
	let allTitles = $state<Title[]>([]);
	let allCharacters = $state<Character[]>([]);
	let allStudios = $state<Studio[]>([]);
	let allPeople = $state<Person[]>([]);
	let charImgUrls = $state<Record<number, string>>({});
	let editStudioRows = $state<{ name: string }[]>([]);
	let editPersonRows = $state<{ role: string; name: string }[]>([]);
	let editCharRows = $state<{ name: string }[]>([]);
	let loadedId = 0;

	const id = $derived(Number($page.params.id));
	const editShelfOptions = $derived(shelves.filter((s) => s.kind === (title?.type ?? '')));
	const displayRelations = $derived.by(() => {
		if (!title) return [];
		const own = (title.relations || []).map((r) => ({ id: r.relatedId, label: r.label, name: r.name || '', cover: r.cover || '', status: r.status || '' }));
		const incoming = (title.reverseRelations || []).map((r) => ({ id: r.relatedId, label: r.label, name: r.name || '', cover: r.cover || '', status: r.status || '' }));
		return [...own, ...incoming];
	});
	const SCORES = [0.5, 1, 1.5, 2, 2.5, 3, 3.5, 4, 4.5, 5];

	function creatorEntries(): { label: string; href?: string }[] {
		if (!title) return [];
		const out: { label: string; href?: string }[] = [];
		for (const p of title.people || []) {
			out.push({ label: `${p.name} (${roleLabel(p.role)})`, href: `/person/${p.id}` });
		}
		for (const s of title.studios || []) {
			out.push({ label: `${s.name} (${roleLabel('studio')})`, href: `/studio/${s.id}` });
		}
		for (const c of title.creators || []) {
			out.push({ label: `${c.name} (${roleLabel(c.role)})` });
		}
		return out;
	}

	$effect(() => {
		if (!editTitle) return;
		if (editTitle.type === 'read' && !READ_CATEGORIES.find((c) => c.id === editTitle.category)) {
			editTitle.category = 'book';
		}
		if (editTitle.type === 'watch' && !WATCH_CATEGORIES.find((c) => c.id === editTitle.category)) {
			editTitle.category = 'movie';
		}
	});

	$effect(() => {
		if (id === loadedId) return;
		loadedId = id;
		load();
	});

	async function load() {
		loading = true;
		title = await titlesApi.get(id);
		relCovers = {};
		charImgUrls = {};
		if (title) {
			if (title.cover) {
				coverUrl = await coverApi.dataURL(title.cover);
			}
			for (const f of title.images || []) {
				await ensureThumb(f);
			}
			for (const r of [...(title.relations || []), ...(title.reverseRelations || [])]) {
				if (r.cover && relCovers[r.relatedId] === undefined) {
					relCovers[r.relatedId] = await coverApi.dataURL(r.cover);
				}
			}
			for (const c of title.characters || []) {
				if (c.mainImage && charImgUrls[c.id] === undefined) {
					charImgUrls[c.id] = await coverApi.dataURL(c.mainImage);
				}
			}
		}
		loading = false;
		await tick();
		updateStripArrows();
	}

	async function ensureThumb(file: string) {
		if (thumbUrls[file] !== undefined) return;
		thumbUrls[file] = '';
		thumbUrls[file] = await coverApi.dataURL(file);
	}

	function lbStep(dir: number) {
		if (!title || title.images.length === 0) return;
		lightboxIdx = (lightboxIdx + dir + title.images.length) % title.images.length;
	}

	function updateStripArrows() {
		const el = stripEl;
		if (!el) return;
		stripCanLeft = el.scrollLeft > 4;
		stripCanRight = el.scrollLeft + el.clientWidth < el.scrollWidth - 4;
	}

	function scrollStrip(dir: number) {
		const el = stripEl;
		if (!el) return;
		el.scrollBy({ left: dir * el.clientWidth * 0.8, behavior: 'smooth' });
	}

	async function adjustProgress(field: string, delta: number) {
		title = await titlesApi.adjustProgress(id, field, delta);
	}

	async function saveStatuses() {
		if (!title) return;
		await titlesApi.save({ ...title });
	}

	function pickStatus(field: 'status' | 'releaseStatus', value: string) {
		if (!title) return;
		title[field] = value;
		statusMenu = '';
		saveStatuses();
	}

	async function pickScore(value: number) {
		if (!title) return;
		title.score = value;
		statusMenu = '';
		await saveStatuses();
	}

	async function startEdit() {
		editTitle = JSON.parse(JSON.stringify(title));
		editTitle.names = [...editTitle.names];
		editTitle.creators = [...editTitle.creators];
		editTitle.images = [...(editTitle.images || [])];
		editTitle.genres = [...editTitle.genres];
		editTitle.tags = [...editTitle.tags];
		editTitle.relations = (editTitle.relations || []).map((r: any) => ({
			relatedId: r.relatedId,
			label: r.label,
			reverseLabel: r.reverseLabel || ''
		}));
		editTitle.reverseRelations = (editTitle.reverseRelations || []).map((r: any) => ({
			relatedId: r.relatedId,
			label: r.label,
			reverseLabel: r.reverseLabel || '',
			name: r.name || ''
		}));
		for (const f of editTitle.images) {
			await ensureThumb(f);
		}
		shelves = (await shelvesApi.list()) || [];
		allTitles = (await titlesApi.list()) || [];
		allCharacters = (await charactersApi.list('name')) || [];
		allStudios = (await studiosApi.list('name')) || [];
		allPeople = (await peopleApi.list('name')) || [];
		editTitle.characters = (editTitle.characters || []).map((c: any) => ({ id: c.id }));
		editStudioRows = (title?.studios || []).map((s) => ({ name: s.name }));
		editPersonRows = (title?.people || []).map((p) => ({ role: p.role, name: p.name }));
		editCharRows = (title?.characters || []).map((c) => ({ name: c.name || '' }));
		editShelfId = shelves.find((s) => s.titleIds.includes(id))?.id ?? 0;
		editShelfInitial = editShelfId;
		editing = true;
	}

	async function saveEdit() {
		if (!editTitle) return;
		editTitle.studios = editStudioRows
			.map((s) => ({ id: 0, name: s.name.trim() }))
			.filter((s) => s.name);
		editTitle.people = editPersonRows
			.map((p) => ({ id: 0, role: p.role, name: p.name.trim() }))
			.filter((p) => p.name);
		editTitle.characters = editCharRows
			.map((c) => ({ id: 0, name: c.name.trim() }))
			.filter((c) => c.name);
		await titlesApi.save(editTitle);
		await titlesApi.updateIncomingRelations(
			id,
			(editTitle.reverseRelations || []).filter((r: any) => r.relatedId > 0)
		);
		if (editShelfId !== editShelfInitial) {
			const current = shelves.filter((s) => s.titleIds.includes(id));
			for (const s of current) {
				if (s.id !== editShelfId) {
					await shelvesApi.setItems(s.id, s.titleIds.filter((x) => x !== id));
				}
			}
			if (editShelfId !== 0) {
				const target = shelves.find((s) => s.id === editShelfId);
				if (target && !target.titleIds.includes(id)) {
					await shelvesApi.setItems(target.id, [...target.titleIds, id]);
				}
			}
		}
		editing = false;
		await load();
	}

	async function deleteTitle() {
		if (!title) return;
		if (!confirm('Удалить этот тайтл?')) return;
		await titlesApi.delete(id);
		goto('/');
	}

	function addName() {
		editTitle.names.push({ kind: 'original', value: '' });
	}
	function removeName(i: number) {
		editTitle.names.splice(i, 1);
	}
	function addStudioRow() {
		editStudioRows.push({ name: '' });
	}
	function removeStudioRow(i: number) {
		editStudioRows.splice(i, 1);
	}
	function addPersonRow() {
		editPersonRows.push({ role: 'author', name: '' });
	}
	function removePersonRow(i: number) {
		editPersonRows.splice(i, 1);
	}
	function addGenre() {
		editTitle.genres.push('');
	}
	function removeGenre(i: number) {
		editTitle.genres.splice(i, 1);
	}
	function addTag() {
		editTitle.tags.push('');
	}
	function removeTag(i: number) {
		editTitle.tags.splice(i, 1);
	}
	function addRelation() {
		editTitle.relations.push({ relatedId: 0, label: '', reverseLabel: '' });
	}
	function removeRelation(i: number) {
		editTitle.relations.splice(i, 1);
	}
	function removeIncomingRelation(i: number) {
		editTitle.reverseRelations.splice(i, 1);
	}
	function relationCandidates(i: number) {
		const picked = editTitle.relations.map((r: any, j: number) => (j === i ? 0 : r.relatedId));
		return allTitles.filter((t) => t.id !== id && !picked.includes(t.id));
	}

	function addCharRow() {
		editCharRows.push({ name: '' });
	}
	function removeCharRow(i: number) {
		editCharRows.splice(i, 1);
	}

	function onCoverInput(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		const reader = new FileReader();
		reader.onload = async () => {
			const dataUrl = reader.result as string;
			editTitle.cover = await coverApi.uploadDataURL(dataUrl);
			coverUrl = await coverApi.dataURL(editTitle.cover);
		};
		reader.readAsDataURL(file);
	}

	async function onImagesInput(e: Event) {
		const input = e.target as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		input.value = '';
		for (const file of files) {
			const dataUrl = await new Promise<string>((resolve) => {
				const reader = new FileReader();
				reader.onload = () => resolve(reader.result as string);
				reader.readAsDataURL(file);
			});
			const name = await coverApi.uploadDataURL(dataUrl);
			if (name && !editTitle.images.includes(name)) {
				editTitle.images.push(name);
				thumbUrls[name] = dataUrl;
			}
		}
	}

	function removeImage(i: number) {
		editTitle.images.splice(i, 1);
	}

	function moveImage(i: number, dir: number) {
		const j = i + dir;
		if (j < 0 || j >= editTitle.images.length) return;
		const f = editTitle.images[i];
		editTitle.images[i] = editTitle.images[j];
		editTitle.images[j] = f;
	}
</script>

<svelte:window
	onkeydown={(e) => {
		if (e.key === 'Escape') {
			statusMenu = '';
			lightboxIdx = -1;
		} else if (e.key === 'ArrowLeft' && lightboxIdx >= 0) {
			lbStep(-1);
		} else if (e.key === 'ArrowRight' && lightboxIdx >= 0) {
			lbStep(1);
		}
	}}
	onclick={() => (statusMenu = '')}
/>

{#if loading}
	<div class="loading">Загрузка…</div>
{:else if !title}
	<div class="loading">Тайтл не найден</div>
{:else}
	<div class="page">
		<div class="top-actions">
			<button class="btn btn-ghost" onclick={() => history.back()}>
				<ArrowLeft size={16} />
				Назад
			</button>
			<div class="action-group">
				<button class="btn" onclick={startEdit}><Edit size={14} /> Редактировать</button>
				<button class="btn" onclick={() => goto(`/title/${id}/notes`)}>
					<NotebookPen size={14} />
					Заметки
				</button>
				<button class="btn btn-danger" onclick={deleteTitle}><Trash2 size={14} /> Удалить</button>
			</div>
		</div>

		{#if editing}
			{@const e = editTitle}
			<div class="edit-panel">
				<h2>Редактирование</h2>

				<div class="form-row">
					<div class="field">
						<span class="label">Тип</span>
						<select class="select" bind:value={e.type}>
							{#each TYPES as t}<option value={t.id}>{t.label}</option>{/each}
						</select>
					</div>
					<div class="field">
						<span class="label">Категория</span>
						<select class="select" bind:value={e.category}>
							{#if e.type === 'read'}
								{#each READ_CATEGORIES as c}<option value={c.id}>{c.label}</option>{/each}
							{:else}
								{#each WATCH_CATEGORIES as c}<option value={c.id}>{c.label}</option>{/each}
							{/if}
						</select>
					</div>
				</div>

				<div class="field">
					<span class="label">Названия</span>
					{#each e.names as n, i}
						<div class="row-2">
							<select class="select sm" bind:value={n.kind}>
								{#each NAME_KINDS as k}<option value={k.id}>{k.label}</option>{/each}
							</select>
							<input class="input" placeholder="Название…" bind:value={n.value} />
							<button class="btn btn-icon sm" onclick={() => removeName(i)}><Minus size={14} /></button>
						</div>
					{/each}
					<button class="btn sm" onclick={addName}><Plus size={14} /> Название</button>
				</div>

				<div class="field">
					<span class="label">Обложка</span>
					<div class="cover-preview">
						{#if coverUrl}<img src={coverUrl} alt="" />{/if}
						<input type="file" accept="image/*" onchange={onCoverInput} />
					</div>
				</div>

				<div class="field">
					<span class="label">Изображения</span>
					{#if e.images.length > 0}
						<div class="gallery-edit">
							{#each e.images as f, i}
								<div class="gallery-thumb">
									<img src={thumbUrls[f]} alt="" />
									<div class="thumb-actions">
										{#if i > 0}
											<button class="btn btn-icon sm" onclick={() => moveImage(i, -1)}><ChevronLeft size={13} /></button>
										{/if}
										{#if i < e.images.length - 1}
											<button class="btn btn-icon sm" onclick={() => moveImage(i, 1)}><ChevronRight size={13} /></button>
										{/if}
										<button class="btn btn-icon sm" onclick={() => removeImage(i)}><X size={13} /></button>
									</div>
								</div>
							{/each}
						</div>
					{/if}
					<input type="file" accept="image/*" multiple onchange={onImagesInput} />
				</div>

				<div class="field">
					<span class="label">Описание</span>
					<textarea class="textarea" rows={4} bind:value={e.synopsis}></textarea>
				</div>

				<div class="field">
					<span class="label">Студии</span>
					{#each editStudioRows as s, i}
						<div class="row-2">
							<input class="input" list="studio-options" placeholder="Название студии…" bind:value={s.name} />
							<button class="btn btn-icon sm" onclick={() => removeStudioRow(i)}><Minus size={14} /></button>
						</div>
					{/each}
					<button class="btn sm" onclick={addStudioRow}><Plus size={14} /> Добавить студию</button>
					<span class="rel-hint">Выберите студию из списка или введите новое название — она создастся автоматически.</span>
					<datalist id="studio-options">
						{#each allStudios as st (st.id)}
							<option value={displayName(st.names)}></option>
						{/each}
					</datalist>
				</div>

				<div class="field">
					<span class="label">Деятели</span>
					{#each editPersonRows as p, i}
						<div class="row-3">
							<select class="select sm" bind:value={p.role}>
								{#each PEOPLE_ROLES as r}<option value={r.id}>{r.label}</option>{/each}
							</select>
							<input class="input" list={'person-options-' + p.role} placeholder="Имя…" bind:value={p.name} />
							<button class="btn btn-icon sm" onclick={() => removePersonRow(i)}><Minus size={14} /></button>
						</div>
					{/each}
					<button class="btn sm" onclick={addPersonRow}><Plus size={14} /> Добавить деятеля</button>
					<span class="rel-hint">Выберите деятеля из списка или введите новое имя — он создастся автоматически.</span>
					{#each PEOPLE_ROLES as r (r.id)}
						<datalist id={'person-options-' + r.id}>
							{#each allPeople.filter((p) => p.role === r.id) as pr (pr.id)}
								<option value={displayName(pr.names)}></option>
							{/each}
						</datalist>
					{/each}
				</div>

				<div class="field">
					<span class="label">Жанры</span>
					{#each e.genres as g, i}
						<div class="row-2">
							<input class="input" placeholder="Жанр…" bind:value={e.genres[i]} />
							<button class="btn btn-icon sm" onclick={() => removeGenre(i)}><Minus size={14} /></button>
						</div>
					{/each}
					<button class="btn sm" onclick={addGenre}><Plus size={14} /> Жанр</button>
				</div>

				<div class="field">
					<span class="label">Теги</span>
					{#each e.tags as t, i}
						<div class="row-2">
							<input class="input" placeholder="Тег…" bind:value={e.tags[i]} />
							<button class="btn btn-icon sm" onclick={() => removeTag(i)}><Minus size={14} /></button>
						</div>
					{/each}
					<button class="btn sm" onclick={addTag}><Plus size={14} /> Тег</button>
				</div>

				<div class="form-row">
					<div class="field">
						<span class="label">Оценка (0–5)</span>
						<input type="number" class="input" min="0" max="5" step="0.5" bind:value={e.score} />
					</div>
					<div class="field">
						<span class="label">Мой статус</span>
						<select class="select" bind:value={e.status}>
							{#each STATUSES as s}<option value={s.id}>{s.label}</option>{/each}
						</select>
					</div>
				</div>

				<div class="field">
					<span class="label">Статус тайтла</span>
					<select class="select" bind:value={e.releaseStatus}>
						<option value="">Не указан</option>
						{#each RELEASE_STATUSES as s}<option value={s.id}>{s.label}</option>{/each}
					</select>
				</div>

				{#if editShelfOptions.length > 0}
					<div class="field">
						<span class="label">Полка</span>
						<select class="select" bind:value={editShelfId}>
							<option value={0}>Без полки</option>
							{#each editShelfOptions as s}<option value={s.id}>{s.name}</option>{/each}
						</select>
					</div>
				{/if}

				{#if e.customList}
					<div class="field">
						<span class="label">Свой список</span>
						<input class="input" bind:value={e.customList} />
					</div>
				{/if}

				<div class="field">
					<span class="label">Персонажи</span>
					{#each editCharRows as char, i}
						<div class="row-2">
							<input class="input" list="character-options" placeholder="Имя персонажа…" bind:value={char.name} />
							<button class="btn btn-icon sm" onclick={() => removeCharRow(i)}><Minus size={14} /></button>
						</div>
					{/each}
					<button class="btn sm" onclick={addCharRow}><Plus size={14} /> Добавить персонажа</button>
					<span class="rel-hint">Выберите персонажа из списка или введите новое имя — он создастся автоматически, и позже его можно будет полностью отредактировать.</span>
					<datalist id="character-options">
						{#each allCharacters as c (c.id)}
							<option value={displayName(c.names)}></option>
						{/each}
					</datalist>
				</div>

				<div class="field">
					<span class="label">Связи</span>
					{#if e.reverseRelations.length > 0}
						<span class="rel-group">Добавленные на этом тайтле</span>
					{/if}
					{#each e.relations as rel, i}
						<div class="rel-edit">
							<div class="row-3">
								<select class="select sm" bind:value={rel.relatedId}>
									<option value={0} disabled hidden>Тайтл…</option>
									{#each relationCandidates(i) as t (t.id)}
										<option value={t.id}>{displayName(t.names)}</option>
									{/each}
								</select>
								<input class="input" placeholder="Метка здесь (например, «Источник»)…" bind:value={rel.label} />
								<button class="btn btn-icon sm" onclick={() => removeRelation(i)}><Minus size={14} /></button>
							</div>
							<input class="input" placeholder="Метка на другом тайтле (например, «Экранизация»)…" bind:value={rel.reverseLabel} />
						</div>
					{/each}
					{#if e.reverseRelations.length > 0}
						<span class="rel-group">Добавленные на других тайтлах</span>
						{#each e.reverseRelations as rel, i}
							<div class="rel-edit">
								<div class="row-3">
									<select class="select sm" disabled>
										<option value={rel.relatedId}>{rel.name || 'Тайтл'}</option>
									</select>
									<input class="input" placeholder="Метка здесь (например, «Источник»)…" bind:value={rel.label} />
									<button class="btn btn-icon sm" onclick={() => removeIncomingRelation(i)}><Minus size={14} /></button>
								</div>
								<input class="input" placeholder="Метка на другом тайтле (например, «Экранизация»)…" bind:value={rel.reverseLabel} />
							</div>
						{/each}
					{/if}
					<button class="btn sm" onclick={addRelation}><Plus size={14} /> Добавить связь</button>
					<span class="rel-hint">Связь можно редактировать с обоих тайтлов; удаление убирает её у обоих.</span>
				</div>

				<div class="field">
					<span class="label">Прогресс</span>
					<div class="progress-fields">
						{#each progressForType(e.type) as f}
							<div class="prog-item">
								<span class="prog-label">{f.label}</span>
								<div class="prog-row">
									<button class="btn btn-icon sm" onclick={() => (e.progress[f.id] = Math.max(0, e.progress[f.id] - 1))}><Minus size={14} /></button>
									<input type="number" class="input sm" min="0" bind:value={e.progress[f.id]} />
									<button class="btn btn-icon sm" onclick={() => (e.progress[f.id] = e.progress[f.id] + 1)}><Plus size={14} /></button>
								</div>
							</div>
						{/each}
						{#if e.type === 'read'}
							<div class="prog-item">
								<span class="prog-label">Вышло глав</span>
								<input type="number" class="input sm" min="0" bind:value={e.progress.totalChapters} />
							</div>
						{:else}
							<div class="prog-item">
								<span class="prog-label">Вышло серий</span>
								<input type="number" class="input sm" min="0" bind:value={e.progress.totalEpisodes} />
							</div>
						{/if}
					</div>
				</div>

				<div class="edit-actions">
					<button class="btn" onclick={() => (editing = false)}>Отмена</button>
					<button class="btn btn-primary" onclick={saveEdit}>Сохранить</button>
				</div>
			</div>
		{:else}
			<div class="detail-header">
				<div class="poster">
					{#if coverUrl}
						<img src={coverUrl} alt="" />
					{:else}
						<div class="poster-placeholder">{title.names.length > 0 ? title.names[0].value[0] : '?'}</div>
					{/if}
				</div>
				<div class="header-info">
					<div class="type-badge">{typeLabel(title.type)} · {categoryLabel(title.category)}</div>
					<h1 class="detail-title">{displayName(title.names)}</h1>
					{#if title.names.length > 1}
						<div class="alt-names">{title.names.slice(1).map((n: any) => n.value).join(' · ')}</div>
					{/if}
					{#if creatorEntries().length > 0}
						<div class="creators">
							{#each creatorEntries() as entry, i}{#if i > 0}{", "}{/if}{#if entry.href}<a class="creator-link" href={entry.href}>{entry.label}</a>{:else}{entry.label}{/if}{/each}
						</div>
					{/if}
					<div class="badges">
						<div class="badge-menu">
							<button
								class="badge"
								style="background:{statusColor(title.status)}22;color:{statusColor(title.status)}"
								onclick={(e) => {
									e.stopPropagation();
									statusMenu = statusMenu === 'status' ? '' : 'status';
								}}
							>
								{statusLabel(title.status)}
							</button>
							{#if statusMenu === 'status'}
								<div class="menu">
									{#each STATUSES as s}
										<button
											class="menu-item"
											class:active={title.status === s.id}
											onclick={(e) => {
												e.stopPropagation();
												pickStatus('status', s.id);
											}}
										>
											<span class="dot" style="background:{s.color}"></span>
											{s.label}
										</button>
									{/each}
								</div>
							{/if}
						</div>
						<div class="badge-menu">
								<button
									class="badge"
									style="background:{releaseStatusColor(title.releaseStatus)}22;color:{releaseStatusColor(title.releaseStatus)}"
									onclick={(e) => {
										e.stopPropagation();
										statusMenu = statusMenu === 'release' ? '' : 'release';
									}}
								>
									{releaseStatusLabel(title.releaseStatus) || 'Не указан'}
								</button>
								{#if statusMenu === 'release'}
									<div class="menu">
										<button
											class="menu-item"
											class:active={title.releaseStatus === ''}
											onclick={(e) => {
												e.stopPropagation();
												pickStatus('releaseStatus', '');
											}}
										>
											<span class="dot" style="background:{releaseStatusColor('')}"></span>
											Не указан
										</button>
										{#each RELEASE_STATUSES as s}
											<button
												class="menu-item"
												class:active={title.releaseStatus === s.id}
												onclick={(e) => {
													e.stopPropagation();
													pickStatus('releaseStatus', s.id);
												}}
											>
												<span class="dot" style="background:{s.color}"></span>
												{s.label}
											</button>
										{/each}
									</div>
								{/if}
							</div>
						<div class="badge-menu">
							<button
								class="badge"
								class:score={title.score > 0}
								class:dim={!(title.score > 0)}
								onclick={(e) => {
									e.stopPropagation();
									statusMenu = statusMenu === 'score' ? '' : 'score';
								}}
							>
								{#if title.score > 0}★ {title.score.toFixed(1)}{:else}☆ Оценка{/if}
							</button>
							{#if statusMenu === 'score'}
								<div class="menu">
									<button
										class="menu-item"
										class:active={!(title.score > 0)}
										onclick={(e) => {
											e.stopPropagation();
											pickScore(0);
										}}
									>
										☆ Не указана
									</button>
									{#each SCORES as v}
										<button
											class="menu-item"
											class:active={title.score === v}
											onclick={(e) => {
												e.stopPropagation();
												pickScore(v);
											}}
										>
											★ {v.toFixed(1)}
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>
					{#if title.genres.length > 0}
						<div class="genre-list">
							{#each title.genres as g}<span class="badge">{g}</span>{/each}
						</div>
					{/if}
					{#if title.tags.length > 0}
						<div class="tag-list">
							{#each title.tags as t}<span class="badge dim">#{t}</span>{/each}
						</div>
					{/if}
				</div>
			</div>

			{#if title.synopsis}
				<section class="section">
					<h3>Описание</h3>
					<p class="synopsis">{title.synopsis}</p>
				</section>
			{/if}

			{#if title.images.length > 0}
				<section class="section">
					<h3>Изображения</h3>
					<div class="strip">
						<button class="strip-arrow" class:off={!stripCanLeft} aria-label="Прокрутить влево" onclick={() => scrollStrip(-1)}>
							<ChevronLeft size={18} />
						</button>
						<div class="strip-row" bind:this={stripEl} onscroll={updateStripArrows}>
							{#each title.images as f, i}
								<button class="strip-thumb" onclick={() => (lightboxIdx = i)}>
									<img src={thumbUrls[f]} alt="" />
								</button>
							{/each}
						</div>
						<button class="strip-arrow" class:off={!stripCanRight} aria-label="Прокрутить вправо" onclick={() => scrollStrip(1)}>
							<ChevronRight size={18} />
						</button>
					</div>
				</section>
			{/if}

				<section class="section">
					<h3>Прогресс</h3>
					<div class="progress-grid">
						{#each progressForType(title.type) as f}
							<div class="prog-block">
								<span class="prog-name">{f.label}</span>
								<div class="prog-controls">
									<button class="btn btn-icon" onclick={() => adjustProgress(f.id, -1)}><Minus size={18} /></button>
									<span class="prog-val">{(title.progress as any)[f.id]}</span>
									<button class="btn btn-icon" onclick={() => adjustProgress(f.id, 1)}><Plus size={18} /></button>
								</div>
							</div>
						{/each}
						{#if title.type === 'read'}
							<div class="prog-block">
								<span class="prog-name">Вышло глав</span>
								<div class="prog-controls">
									<button class="btn btn-icon" onclick={() => adjustProgress('totalChapters', -1)}><Minus size={18} /></button>
									<span class="prog-val">{title.progress.totalChapters}</span>
									<button class="btn btn-icon" onclick={() => adjustProgress('totalChapters', 1)}><Plus size={18} /></button>
								</div>
							</div>
						{:else}
							<div class="prog-block">
								<span class="prog-name">Вышло серий</span>
								<div class="prog-controls">
									<button class="btn btn-icon" onclick={() => adjustProgress('totalEpisodes', -1)}><Minus size={18} /></button>
									<span class="prog-val">{title.progress.totalEpisodes}</span>
									<button class="btn btn-icon" onclick={() => adjustProgress('totalEpisodes', 1)}><Plus size={18} /></button>
								</div>
							</div>
						{/if}
					</div>
				</section>

			{#if title.characters.length > 0}
				<section class="section">
					<h3>Персонажи</h3>
					<div class="relations">
						{#each title.characters as c (c.id)}
							<button class="rel-card" onclick={() => goto(`/character/${c.id}`)}>
								<span class="rel-poster">
									{#if charImgUrls[c.id]}
										<img src={charImgUrls[c.id]} alt="" />
									{:else}
										<span class="rel-ph">{(c.name || '?').slice(0, 1).toUpperCase()}</span>
									{/if}
									<span class="rel-name">{c.name || 'Без имени'}</span>
								</span>
							</button>
						{/each}
					</div>
				</section>
			{/if}

			{#if displayRelations.length > 0}
				<section class="section">
					<h3>Связи</h3>
					<div class="relations">
						{#each displayRelations as r (r.id + ':' + r.label)}
							<button class="rel-card" onclick={() => goto(`/title/${r.id}`)}>
								<span class="rel-poster">
									{#if relCovers[r.id]}
										<img src={relCovers[r.id]} alt="" />
									{:else}
										<span class="rel-ph">{(r.name || '?').slice(0, 1).toUpperCase()}</span>
									{/if}
									{#if r.label}<span class="rel-label" style="background:{statusColor(r.status)}22;color:{statusColor(r.status)};border-color:{statusColor(r.status)}66">{r.label}</span>{/if}
									<span class="rel-name">{r.name || 'Без названия'}</span>
								</span>
							</button>
						{/each}
					</div>
				</section>
			{/if}

			{#if lightboxIdx >= 0 && title}
				<div class="lightbox">
					<button class="lb-backdrop" aria-label="Закрыть" onclick={() => (lightboxIdx = -1)}></button>
					<img class="lb-img" src={thumbUrls[title.images[lightboxIdx]]} alt="" />
					{#if title.images.length > 1}
						<button class="lb-arrow lb-prev" aria-label="Предыдущее" onclick={() => lbStep(-1)}><ChevronLeft size={26} /></button>
						<button class="lb-arrow lb-next" aria-label="Следующее" onclick={() => lbStep(1)}><ChevronRight size={26} /></button>
						<span class="lb-counter">{lightboxIdx + 1} / {title.images.length}</span>
					{/if}
					<button class="lb-close" aria-label="Закрыть" onclick={() => (lightboxIdx = -1)}><X size={18} /></button>
				</div>
			{/if}
		{/if}
	</div>
{/if}

<style>
	.page {
		max-width: 1080px;
		margin: 0 auto;
	}
	.loading {
		text-align: center;
		padding: 60px;
		color: var(--text-dim);
	}
	.top-actions {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 24px;
		flex-wrap: wrap;
	}
	.action-group {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	.btn-ghost {
		background: transparent;
		color: var(--text-dim);
	}
	.btn-ghost:hover {
		color: var(--text);
	}

	.detail-header {
		display: flex;
		gap: 32px;
		margin-bottom: 28px;
		padding-bottom: 28px;
		border-bottom: 1px solid var(--border);
	}
	.poster {
		width: 220px;
		flex-shrink: 0;
	}
	.poster img {
		width: 100%;
		border-radius: var(--radius-lg);
		border: 1px solid var(--border);
		box-shadow: var(--shadow);
	}
	.poster-placeholder {
		width: 100%;
		aspect-ratio: 2 / 3;
		border-radius: var(--radius-lg);
		background: linear-gradient(135deg, var(--accent-soft), var(--bg-elev-2));
		border: 1px solid var(--border);
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 64px;
		font-weight: 800;
		color: var(--accent-strong);
	}
	.header-info {
		flex: 1;
		min-width: 0;
		padding-top: 4px;
	}
	.type-badge {
		font-size: 12.5px;
		font-weight: 600;
		color: var(--accent-strong);
		margin-bottom: 8px;
	}
	.detail-title {
		font-size: 34px;
		font-weight: 700;
		line-height: 1.15;
		margin-bottom: 6px;
	}
	.alt-names {
		font-size: 14px;
		color: var(--text-faint);
		line-height: 1.5;
		margin-bottom: 10px;
	}
	.creators {
		font-size: 14px;
		color: var(--text-dim);
		margin-bottom: 14px;
	}
	.creator-link {
		color: var(--accent-strong);
		text-decoration: none;
	}
	.creator-link:hover {
		text-decoration: underline;
	}
	.badges {
		display: flex;
		gap: 8px;
		margin-bottom: 14px;
		flex-wrap: wrap;
	}
	.badge.score {
		background: var(--accent-soft);
		color: var(--accent-strong);
	}
	.badge.dim {
		background: var(--bg-elev-2);
		color: var(--text-dim);
	}
	.badge-menu {
		position: relative;
	}
	.menu {
		position: absolute;
		top: calc(100% + 6px);
		left: 0;
		z-index: 20;
		min-width: 170px;
		background: var(--bg-elev);
		border: 1px solid var(--border);
		border-radius: var(--radius-sm);
		box-shadow: var(--shadow);
		padding: 4px;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.menu-item {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 6px 10px;
		border-radius: var(--radius-sm);
		font-size: 12px;
		text-align: left;
		color: var(--text);
	}
	.menu-item:hover {
		background: var(--bg-elev-2);
	}
	.menu-item.active {
		color: var(--accent-strong);
		font-weight: 600;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		flex: none;
	}
	.genre-list,
	.tag-list {
		display: flex;
		gap: 4px;
		flex-wrap: wrap;
		margin-bottom: 4px;
	}

	.section {
		margin-bottom: 28px;
		padding-top: 24px;
		border-top: 1px solid var(--border);
	}
	.section:first-of-type {
		border-top: none;
		padding-top: 0;
	}
	.section h3 {
		font-size: 18px;
		font-weight: 700;
		margin-bottom: 14px;
	}
	.synopsis {
		color: var(--text-dim);
		line-height: 1.7;
		font-size: 14.5px;
		max-width: 78ch;
	}

	.strip {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.strip-arrow {
		flex: none;
		width: 34px;
		height: 34px;
		border-radius: 50%;
		border: 1px solid var(--border);
		background: var(--bg-elev);
		color: var(--text-dim);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.strip-arrow:hover {
		color: var(--text);
		background: var(--bg-elev-2);
	}
	.strip-arrow.off {
		visibility: hidden;
	}
	.strip-row {
		display: flex;
		gap: 8px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.strip-row::-webkit-scrollbar {
		display: none;
	}
	.strip-thumb {
		flex: none;
		padding: 0;
		border: 1px solid var(--border);
		border-radius: var(--radius-sm);
		overflow: hidden;
		cursor: zoom-in;
		background: var(--bg-elev);
	}
	.strip-thumb img {
		display: block;
		width: 90px;
		height: 120px;
		object-fit: cover;
	}
	.lightbox {
		position: fixed;
		inset: 0;
		background: rgba(0, 0, 0, 0.88);
		z-index: 100;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.lb-backdrop {
		position: absolute;
		inset: 0;
		background: transparent;
		border: none;
		padding: 0;
		cursor: zoom-out;
	}
	.lb-img {
		position: relative;
		max-width: 88vw;
		max-height: 86vh;
		border-radius: var(--radius);
		box-shadow: var(--shadow);
		pointer-events: none;
	}
	.lb-arrow {
		position: absolute;
		top: 50%;
		transform: translateY(-50%);
		width: 46px;
		height: 46px;
		border-radius: 50%;
		border: none;
		background: rgba(0, 0, 0, 0.55);
		color: #fff;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.lb-arrow:hover {
		background: rgba(0, 0, 0, 0.8);
	}
	.lb-prev {
		left: 18px;
	}
	.lb-next {
		right: 18px;
	}
	.lb-close {
		position: absolute;
		top: 16px;
		right: 16px;
		width: 38px;
		height: 38px;
		border-radius: 50%;
		border: none;
		background: rgba(0, 0, 0, 0.55);
		color: #fff;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.lb-counter {
		position: absolute;
		bottom: 18px;
		left: 50%;
		transform: translateX(-50%);
		background: rgba(0, 0, 0, 0.55);
		color: #fff;
		font-size: 13px;
		padding: 4px 12px;
		border-radius: 99px;
	}
	.gallery-edit {
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
		margin-bottom: 8px;
	}
	.gallery-thumb {
		width: 84px;
	}
	.gallery-thumb img {
		width: 84px;
		height: 112px;
		object-fit: cover;
		display: block;
		border-radius: 6px;
		border: 1px solid var(--border);
	}
	.thumb-actions {
		display: flex;
		gap: 2px;
		margin-top: 4px;
	}

	.progress-grid {
		display: flex;
		gap: 12px;
		flex-wrap: wrap;
	}
	.prog-block {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		min-width: 132px;
		padding: 14px 18px;
		background: var(--bg-elev);
		border: 1px solid var(--border);
		border-radius: var(--radius);
	}
	.prog-name {
		font-size: 12px;
		color: var(--text-dim);
	}
	.prog-controls {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.prog-val {
		font-size: 22px;
		font-weight: 700;
		min-width: 40px;
		text-align: center;
	}

	.relations {
		display: flex;
		flex-wrap: wrap;
		gap: 14px;
	}
	.rel-card {
		padding: 0;
		background: none;
		border: none;
		cursor: pointer;
	}
	.rel-poster {
		position: relative;
		display: flex;
		align-items: center;
		justify-content: center;
		width: 128px;
		aspect-ratio: 2 / 3;
		border-radius: var(--radius);
		overflow: hidden;
		border: 1px solid var(--border);
		background: var(--bg-elev-2);
		box-shadow: var(--shadow);
	}
	.rel-poster img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		display: block;
		transition: transform 0.25s ease;
	}
	.rel-card:hover .rel-poster img {
		transform: scale(1.04);
	}
	.rel-ph {
		font-size: 40px;
		font-weight: 800;
		color: var(--accent-strong);
	}
	.rel-label {
		position: absolute;
		top: 8px;
		left: 8px;
		right: 8px;
		padding: 3px 6px;
		font-size: 10px;
		font-weight: 600;
		letter-spacing: 0.02em;
		border: 1px solid transparent;
		border-radius: 6px;
		text-align: center;
		pointer-events: none;
	}
	.rel-name {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		padding: 22px 8px 8px;
		font-size: 12px;
		font-weight: 600;
		line-height: 1.25;
		color: #fff;
		text-align: center;
		background: linear-gradient(to top, rgba(0, 0, 0, 0.8), rgba(0, 0, 0, 0));
		pointer-events: none;
	}

	.edit-panel {
		background: var(--bg-elev);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		padding: 24px 28px;
	}
	.edit-panel h2 {
		font-size: 22px;
		margin-bottom: 20px;
	}
	.form-row {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 14px;
	}
	.row-2 {
		display: flex;
		gap: 6px;
		margin-bottom: 6px;
	}
	.row-3 {
		display: flex;
		gap: 6px;
		margin-bottom: 6px;
	}
	.row-2 .input,
	.row-3 .input {
		flex: 1;
	}
	.rel-edit {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin-bottom: 8px;
	}
	.rel-group {
		display: block;
		font-size: 12px;
		font-weight: 600;
		color: var(--text-dim);
		margin-bottom: 6px;
	}
	.rel-hint {
		display: block;
		font-size: 11px;
		color: var(--text-dim);
		margin-top: 6px;
	}
	.sm {
		width: auto;
		min-width: 100px;
		padding: 6px 10px;
		font-size: 12px;
	}
	.btn.sm {
		padding: 5px 10px;
		font-size: 12px;
	}
	.btn-icon.sm {
		width: 30px;
		height: 30px;
		min-width: 30px;
	}
	.cover-preview {
		display: flex;
		gap: 12px;
		align-items: center;
	}
	.cover-preview img {
		height: 80px;
		border-radius: 8px;
	}
	.progress-fields {
		display: flex;
		gap: 20px;
		flex-wrap: wrap;
	}
	.prog-item {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.prog-label {
		font-size: 12px;
		color: var(--text-dim);
	}
	.prog-row {
		display: flex;
		align-items: center;
		gap: 4px;
	}
	.input.sm {
		width: 70px;
		text-align: center;
	}
	.edit-actions {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
		margin-top: 18px;
	}

	@media (max-width: 640px) {
		.top-actions {
			align-items: stretch;
		}
		.action-group {
			width: 100%;
		}
		.action-group .btn {
			flex: 1;
		}
		.detail-header {
			flex-direction: column;
			align-items: center;
			text-align: center;
		}
		.poster {
			width: 160px;
		}
		.detail-title {
			font-size: 26px;
		}
		.badges,
		.genre-list,
		.tag-list {
			justify-content: center;
		}
		.form-row {
			grid-template-columns: 1fr;
		}
	}
</style>
