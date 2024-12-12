<script lang="ts">
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    let subscribed = $state<boolean>(data.subscribed);

    function toggle_subscribed() {
        subscribed = !subscribed
    }
</script>

<div class="flex">
<h1 class="text-3xl font-bold p-3 text-white">r/{ data.body.subreddit.name }</h1>

{#if data.authenticated}
<div class="content-center p-4">
    <button onclick={toggle_subscribed} class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">
     {#if !subscribed}
        <a data-sveltekit-preload-data="tap" href={'/subscribe/' + data.body.subreddit.name}>Join</a>
    {:else}
        <a data-sveltekit-preload-data="tap" href={'/unsubscribe/' + data.body.subreddit.name}>Leave</a>
    {/if}
    </button>
</div>

<div class="content-center p-4">
    <button class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">
        New Post</button>
</div>
{:else}
<div class="p-4 font-semibold text-white">Login to subscribe and post!</div>
{/if}
</div>