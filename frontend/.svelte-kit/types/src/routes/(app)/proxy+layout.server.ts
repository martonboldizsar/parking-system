// @ts-nocheck
import { redirect } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';
import { AUTH_COOKIE, authApi } from '$lib/api';
import { roleFromJWT } from '$lib/roles';

export const load = async ({ cookies, url }: Parameters<LayoutServerLoad>[0]) => {
    const token = cookies.get(AUTH_COOKIE);
    if (!token) {
        const next = encodeURIComponent(url.pathname + url.search);
        throw redirect(302, `/login?next=${next}`);
    }

    const sitesRes = await authApi(token, '/api/v1/sites');
    const sites: { ID: string; Name: string; Description: string; TotalSlots: number }[] =
        sitesRes.ok ? await sitesRes.json() : [];

    const role = roleFromJWT(token);

    return { token, sites, role };
};
