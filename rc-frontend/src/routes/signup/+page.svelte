<script lang="ts">
	import type { PageData, ActionData } from './$types';

	let { data, form }: { data: PageData, form: ActionData } = $props();
</script>


<h1 class="text-white font-bold text-xl mb-6">Signup page</h1>

<form method="POST">
    {#if form?.incorrect}<p class="error">Username already taken</p>{/if}
    <div class="mb-4">
        <label class="block text-gray-500 font-bold mb-2 p-2">
            Username
            <input type="text" name="username" value={form?.username ?? ''} class="shadow appearance-none border rounded w-[25%] py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline">
        </label>  
        </div>
        <div class="mb-4">
        <label class="block text-gray-500 font-bold mb-2 p-3">
            Password
            <input type="password" name="password" class="shadow appearance-none border rounded w-[25%] py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline">
        </label>
        </div>
        <button class="px-4 py-1 text-sm text-purple-600 font-semibold rounded-full border border-purple-200 hover:text-white
        hover:bg-purple-600 hover:border-transparent focus:outline-none focus:ring-2 focus:ring-purple-600 focus:ring-offset-2">Sign up!</button>
</form>