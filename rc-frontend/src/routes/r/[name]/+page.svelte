<script lang="ts">
	import { redirect } from "@sveltejs/kit";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    //let authenticated = $state<boolean>(false);
    //let show_auth_popup = $state<boolean>(false);

    console.log(data)
</script>

<div class="flex">
<h1 class="text-3xl font-bold p-3 text-white">r/{ data.body.subreddit.name }</h1>

{#if data.authenticated}
<div class="content-center p-4">
    <a class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2"
        href={'/subscribe/' + data.body.subreddit.name}>Join</a>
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