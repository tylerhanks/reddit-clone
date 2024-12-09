import type { PageServerLoad } from "./$types";
import { fail } from "@sveltejs/kit";

export const load : PageServerLoad = async () => {
    const url = 'http://localhost:8080/subreddits/recent'

    const response = await fetch(url)

    if (!response.ok) {
        console.log("Fail response")
        return { fail: true }
    }

    const body = await response.json()

    console.log(body)

    return { subreddits: body }
};