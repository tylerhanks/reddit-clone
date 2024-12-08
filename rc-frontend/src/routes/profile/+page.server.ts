import type { PageServerLoad } from './$types';
import { fail } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ cookies }) => {
    const session_token = cookies.get('sessiontoken');
    const url = "http://localhost:8080/protected"

    const params = {
        headers:{
            "Authorization": "Bearer " + session_token
        },
        method: "GET"
    };

    const me_response = await fetch(url + '/me', params)

    if (!me_response.ok) {
        return fail(400, { authfailure: true });
    }

    const user = await me_response.json()

    const karma_response = await fetch(url + '/me/karma', params)

    if (!karma_response.ok) {
        console.log('Failed to get karma')
        return fail(400, { authfailure: true });
    }
    const karma_body = await karma_response.json()

    const karma = karma_body.karma

    return { user, karma };
};