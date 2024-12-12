import type { PageServerLoad, Actions } from "./$types";
import { error } from "@sveltejs/kit";

export const actions = {
    default: async ({ cookies, request, params }) => {
        const data = await request.formData();
        //console.log(data);

        const title = data.get('title');
        const content = data.get('content');
        const subreddit_id = data.get('subreddit_id')
        const sessiontoken = cookies.get('sessiontoken')



        const request_params = {
            headers:{
                "Authorization": "Bearer " + cookies.get('sessiontoken'),
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ title: title?.toString(), content: content?.toString() }),
            method: "POST"
        }
    }
} satisfies Actions;

export const load : PageServerLoad = async ({ cookies, params }) => {
    //const url = 'http://localhost:8080/subreddits/popularposts/'
    const url = 'http://localhost:8080/'

    const response = await fetch(url + 'subreddits/popularposts/' + params.name)

    if (!response.ok) {
        error(404, 'Not found')
    }

    const body = await response.json()

    const request_params = {
        headers:{
            "Authorization": "Bearer " + cookies.get('sessiontoken')
        }
    }

    const auth_response = await fetch(url + 'protected/me', request_params)

    var authenticated : boolean

    if (!auth_response.ok) {
        authenticated = false
    } else {
        authenticated = true
    }

    var subscribed : boolean

    const subscribed_response = await fetch(url + 'protected/me/issubscribed/' + body.subreddit.id, request_params)

    var subscribed : boolean

    if (!subscribed_response.ok) {
        subscribed = false
    } else {
        subscribed = await subscribed_response.json()
    }

    return { body: body, authenticated: authenticated, subscribed: subscribed }

}