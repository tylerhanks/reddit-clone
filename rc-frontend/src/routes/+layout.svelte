<script lang="ts">
	import '../app.css';
	let { children } = $props();
</script>

<div class="fixed top-0 left-0 h-12 w-screen bg-violet-900 text-white shadow-lg text-center">
<nav>
    <a href="/">home</a>
    <a href="/about">about</a>
    <a href="/login">login</a>
    <a href="/signup">signup</a>
	<a href="/profile">profile</a>
</nav>
</div>

<div class="h-screen bg-neutral-900 p-12">
{@render children()}
</div>
