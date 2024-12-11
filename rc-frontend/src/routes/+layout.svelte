<script lang="ts">
	import '../app.css';
	let { children } = $props();
</script>
<!--
<header class="mt-auto fixed top-0 left-0 h-12 w-screen bg-violet-900 text-white shadow-lg text-center">
<nav>
    <a href="/" class="p-4">home</a>
    <a href="/about" class="p-4">about</a>
    <a href="/login" class="p-4">login</a>
    <a href="/signup" class="p-4">signup</a>
	<a href="/profile" class="p-4">profile</a>
</nav>
</header>

<div class="h-screen bg-neutral-900 p-12">
{@render children()}
</div>-->

<div class="w-full flex flex-col sm:flex-row flex-grow overflow-hidden bg-neutral-800">
    <div class="sm:w-1/3 md:1/4 w-full flex-shrink flex-grow-0 p-4">
        <div class="sticky top-0 p-4 bg-neutral-900 rounded-xl w-full">
            <ul class="flex sm:flex-col overflow-hidden content-center justify-between">
                 <!-- nav goes here -->
                <li class="px-4 py-2 text-purple-600 hover:bg-purple-600 font-semibold hover:text-white rounded"><a href="/" class="p-4">home</a></li>
                <li class="px-4 py-2 text-purple-600 hover:bg-purple-600 font-semibold hover:text-white rounded"><a href="/about" class="p-4">about</a></li>
                <li class="px-4 py-2 text-purple-600 hover:bg-purple-600 font-semibold hover:text-white rounded"><a href="/login" class="p-4">login</a></li>
                <li class="px-4 py-2 text-purple-600 hover:bg-purple-600 font-semibold hover:text-white rounded"><a href="/signup" class="p-4">signup</a></li>
	            <li class="px-4 py-2 text-purple-600 hover:bg-purple-600 font-semibold hover:text-white rounded"><a href="/profile" class="p-4">profile</a></li>
            </ul>
        </div>
    </div>
    <main role="main" class="w-full h-screen flex-grow p-3 overflow-auto">
        {@render children()}
    </main>
</div>
