import type { Actions } from './$types'
import { fail } from '@sveltejs/kit'

export const actions = {
    default: async ({ cookies, request }) => {
        const url ='http://localhost:8080/'
        const data = await request.formData();
        console.log(data);
        const username = data.get('username');
        const password = data.get('password');

		if (!username) {
			return fail(400, { username, missing: true });
		}
        if (!password) {
            return fail(400, { password, missing: true});
        }

        const params = {
            headers:{
                "Content-Type":"application/json"
            },
            body: JSON.stringify({ username: username.toString(), password: password.toString() }),
            method: "POST"
        };

        const signup_response = await fetch(url + 'register', params);

        if (!signup_response.ok) {
            return fail(400, { username, incorrect: true });
        }

        return { success: true };

    }
} satisfies Actions;