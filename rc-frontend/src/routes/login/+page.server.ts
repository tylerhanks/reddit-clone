import type { Actions } from './$types'
import { fail } from '@sveltejs/kit'

export const actions = {
    default: async ({ cookies, request }) => {
        const url ='http://localhost:8080/'
        const data = await request.formData();

        const username = data.get('username')
        const password = data.get('password')

        if (!username) {
            return fail(400, { username, missing: true });
        }
        if (!password) {
            return fail(400, { password, missing: true });
        }

        const params = {
            headers:{
                "Content-Type":"application/json"
            },
            body: JSON.stringify({ username: username.toString(), password: password.toString() }),
            method: "POST"
        };

        const login_response = await fetch(url + 'login', params)

        if (!login_response.ok) {
            return fail(400, { username, incorrect: true });
        }

        const response_body = await login_response.json()

        const session_token = response_body["token"]

        cookies.set('sessiontoken', session_token, { path: '/' })
    } 
} satisfies Actions;