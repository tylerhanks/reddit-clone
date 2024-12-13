<script lang="ts">
    let { title, content, author, upvotes, id, subname } = $props();

</script>

<div class="bg-inherit hover:bg-neutral-900 border rounded-md border-neutral-800 hover:border-neutral-900">
<div>
    <h1 class="text-sm p-2 text-gray-500">{author}</h1>
    <a href={subname + "/posts/" + id} class="text-xl p-3 text-purple-600 font-bold">{title}</a>
</div>
<div>
    <p class="text-white p-4">{content}</p>
</div>
</div>