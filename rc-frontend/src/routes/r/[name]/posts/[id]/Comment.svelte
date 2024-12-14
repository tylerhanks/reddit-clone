<script lang="ts">
    let { content, level } = $props();

</script>

<!--<p class={'text-white indent-'+level}>{content}</p>-->
<div class={"p-4 pl-" + level * 4}>
<p class="text-white">Comment: {content}</p>
</div>