<script lang="ts">
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    console.log(data)
</script>

<h1 class="text-3xl font-bold text-center text-white">r/{ data.subreddit.name }</h1>