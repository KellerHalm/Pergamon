<script lang="ts">
	import CharacterForm from '$lib/components/CharacterForm.svelte';
</script>

<div class="page">
	<h1>Добавить персонажа</h1>
	<CharacterForm />
</div>

<style>
	.page {
		max-width: 760px;
		margin: 0 auto;
	}
	h1 {
		font-size: 30px;
		font-weight: 700;
		line-height: 1.15;
		margin-bottom: 22px;
	}
</style>
