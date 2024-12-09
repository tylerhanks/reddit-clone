<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<h1>User profile</h1>

<p>Username: { data.user.username }</p>
<p>Joined: { data.user.created_at }</p>
<p>Karma: { data.karma }</p>