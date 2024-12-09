import type { PageServerLoad } from "./$types";

export const load : PageServerLoad = async ({ params }) => {
    const url = 'http://localhost:8080/subreddits/popularposts/'

    const response = await fetch(url + params.name)

    if (!response.ok) {
        console.log("Fail response")
        return { fail: true }
    }

    const body = await response.json()

    return body

}