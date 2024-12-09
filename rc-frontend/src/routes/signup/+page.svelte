<script lang="ts">
	import type { PageData, ActionData } from './$types';

	let { data, form }: { data: PageData, form: ActionData } = $props();
</script>


<h1>Signup page</h1>

<form method="POST">
    {#if form?.incorrect}<p class="error">Username already taken</p>{/if}
    <label>
        Username
        <input type="text" name="username" value={form?.username ?? ''}>
    </label>  
    <label>
        Password
        <input type="password" name="password">
    </label>
    <button>Sign up!</button>
</form>