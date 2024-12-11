<script lang="ts">
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    console.log(data)

    
</script>

<div class="flex">
<h1 class="text-3xl font-bold p-3 text-white">r/{ data.subreddit.name }</h1>

<div class="content-center p-4">
    <button class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">
        Join</button>
</div>

<div class="content-center p-4">
    <button class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">
        New Post</button>
</div>
</div>