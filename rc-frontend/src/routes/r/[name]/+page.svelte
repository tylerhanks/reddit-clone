<script lang="ts">
    import type { PageData } from "./$types";
    import Post from "./Post.svelte";

    let { data, form } = $props();

    //console.log(data)

    let subscribed = $state<boolean>(data.subscribed);
    let show_newpost_form = $state<boolean>(false);

    let posts = $state(data.body.posts);
    $state.snapshot(posts);

    // TODO: handle form errors.
</script>

<!--Subreddit name-->
<div class="flex">
<h1 class="text-3xl font-bold p-3 text-white">r/{ data.body.subreddit.name }</h1>

{#if data.authenticated}
<div class="content-center p-4">
    <button onclick={() => subscribed = !subscribed} class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">
     {#if !subscribed}
        <a data-sveltekit-preload-data="tap" href={'/subscribe/' + data.body.subreddit.name}>Join</a>
    {:else}
        <a data-sveltekit-preload-data="tap" href={'/unsubscribe/' + data.body.subreddit.name}>Leave</a>
    {/if}
    </button>
</div>

<div class="content-center p-4">
    <button onclick={() => show_newpost_form = true} class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">
        New Post</button>
</div>
{:else}
<div class="p-4 font-semibold text-white">Login to subscribe and post!</div>
{/if}
</div>

<!--Subreddit posts-->
<div>
    <ul>
    {#each posts as p, i}
        <li>
            <Post title={p.title} content={p.content} author={p.author_name} upvotes={p.upvotes} id={p.id} subname={p.subreddit_name}></Post>
            {#if i < (posts.length-1)}<div class="w-full border-gray-400 border-t"></div>{/if}
        </li>
    {/each}
    </ul>
</div>

{#if show_newpost_form}
<div class="bg-neutral-900 rounded-2xl w-[50%] h-[60%] my-auto mx-auto absolute inset-0 text-gray-600 p-4 py-8">

    <button onclick={() => show_newpost_form = false}
        class="bg-neutral-800 rounded-full flex items-center justify-center text-xl uppercase absolute -right-4 -top-4 w-10 h-10 text-purple-600 font-semibold border border-purple-200 hover:text-white
     hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2 cursor-pointer">
        X
    </button>

    <!-- title -->
    <h1 class="text-2xl text-purple-600 font-bold">
        Create post:
    </h1>

    <form method="POST">    
        <div class="mb-4">
            <label class="block text-gray-500 font-bold mb-2" for="title">
                Title
            </label>
            <input name="title" class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline" id="title" type="text" placeholder="Title" required>
        </div>
        <div class="mb-4">
            <label for="content" class="block text-gray-500 font-bold mb-2">
                Content
            </label>
            <textarea name="content" rows="10" placeholder="Enter markdown..." class="resize-none shadow appearance-none border rounded w-full mb-2" required></textarea>
        </div>
        <input type="hidden" name="subreddit_id" value={data.body.subreddit.id} />
        <button class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
         hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">Post!</button>
    </form>
</div>

{/if}
