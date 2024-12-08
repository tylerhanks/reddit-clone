<script lang="ts">
	import type { PageData, ActionData } from './$types';

	let { data, form }: { data: PageData, form: ActionData } = $props();
</script>

<h1>Login page</h1>
<form method="POST">
    {#if form?.incorrect}<p class="error">Invalid username</p>{/if}
    <label>
        Username
        <input type="text" name="username" value={form?.username ?? ''}>
    </label>  
    <label>
        Password
        <input type="password" name="password">
    </label>
    <button>Log in!</button>
</form>