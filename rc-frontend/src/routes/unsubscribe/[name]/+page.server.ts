import type { PageServerLoad } from "./$types";
import { error, redirect } from "@sveltejs/kit";

export const load : PageServerLoad = async ({ cookies, params }) => {
    const session_token = cookies.get('sessiontoken')
    const url = "http://localhost:8080/"

    const response1 = await fetch(url + 'subreddits/' + params.name)

    if (!response1.ok) {
        error(404, 'Not found');
    }

    const subreddit = await response1.json()

    const request_params = {
        headers:{
            "Authorization": "Bearer " + session_token
        },
        method: "POST"
    }

    const response2 = await fetch(url + 'protected/subreddits/leave/' + subreddit.id, request_params)

    if (!response2.ok) {
        error(404, 'Not found')
    }

    redirect(303, '/r/'+params.name)
}