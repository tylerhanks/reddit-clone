<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

    //console.log(data.subreddits[0])
</script>

<h1 class="text-3xl font-bold p-2 py-6 text-white">Welcome to reddit-clone!</h1>

<div>
<ul>
{#each data.subreddits as subreddit }
    <li>
        <a class="text-white font-semibold text-xl p-3" href={'/r/' + subreddit.name}>r/{subreddit.name}</a>
        <p class="text-white p-4">{ subreddit.description }</p><br>
    </li>
{/each}
</ul>
</div>

