<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<h1 class="text-white font-bold text-xl p-2">User profile</h1>

<p class="text-white p-4">Username: { data.user.username }</p>
<p class="text-white p-4">Joined: { data.user.created_at }</p>
<p class="text-white p-4">Karma: { data.karma }</p>