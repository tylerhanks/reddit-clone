<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

    console.log(data)
</script>

<h1>User profile</h1>

<p>Username: { data.user.username }</p>