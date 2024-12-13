<script lang="ts">
    import type { PageData } from "./$types";
    import Post from "../../Post.svelte";
    import Comment from "./Comment.svelte";

    let { data } = $props();

    const threads = data.body.threads
    let p = $state(threads[0])
    let comments = $state(threads.slice(1, threads.length));

</script>

<Post title={p.title} content={p.content} author={p.author_name} upvotes={p.upvotes} id={p.id} subname={p.subreddit_name}></Post>

{#each comments as c}
    <Comment content={c.content} level={c.level}></Comment>
{/each}