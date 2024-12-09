<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

    console.log(data.subreddits[0])
</script>

<h1 class="text-3xl font-bold underline">Welcome to reddit-clone!</h1>

<div>
<ul>
{#each data.subreddits as subreddit }
    <li>
        <a href={'/r/' + subreddit.name}>r/{subreddit.name}</a>
        <p>{ subreddit.description }</p><br>
    </li>
{/each}
</ul>
</div>

