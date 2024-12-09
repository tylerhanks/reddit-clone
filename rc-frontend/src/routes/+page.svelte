<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

    console.log(data.subreddits[0])
</script>

<h1 class="text-3xl font-bold underline">Welcome to reddit-clone!</h1>

<ul>
{#each data.subreddits as subreddit }
    <li>r/{ subreddit.name }</li>
{/each}
</ul>

<p>Test</p>
