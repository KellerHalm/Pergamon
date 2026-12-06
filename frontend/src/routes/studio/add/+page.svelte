<script lang="ts">
	import StudioForm from '$lib/components/StudioForm.svelte';
</script>

<div class="page">
	<h1>Добавить студию</h1>
	<StudioForm />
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
