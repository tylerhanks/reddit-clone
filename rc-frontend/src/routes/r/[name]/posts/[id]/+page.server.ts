import type { PageServerLoad, Actions } from "./$types";
import { error } from "@sveltejs/kit";
import { fail } from "@sveltejs/kit";

export const load : PageServerLoad = async ({ cookies, params }) => {
    const url = 'http://localhost:8080/comments/' + params.id

    const response = await fetch(url)

    if (!response.ok) {
        error(404, 'Not found');
    }

    const body = await response.json();

    const request_params = {
        headers:{
            "Authorization": "Bearer " + cookies.get('sessiontoken')
        }
    }

    const auth_response = await fetch('http://localhost:8080/protected/me', request_params)

    var authenticated : boolean

    if (!auth_response.ok) {
        authenticated = false
    } else {
        authenticated = true
    }
    console.log(body)
    return { body: body, authenticated: authenticated }
};