<script lang="ts">
	import '../app.css';
	let { children } = $props();
</script>


<nav>
    <a href="/">home</a>
    <a href="/about">about</a>
    <a href="/login">login</a>
    <a href="/signup">signup</a>
	<a href="/profile">profile</a>
</nav>

{@render children()}
