// @ts-nocheck
import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { authApi } from '$lib/api';

export const load = async ({ parent }: Parameters<PageServerLoad>[0]) => {
    const { token, role } = await parent();
    // Only users see this page; all other roles go to the full sites page (or invitations for visitor)
    if (role === 'visitor') {
        throw redirect(302, '/invitations');
    }
    if (role !== 'user') {
        throw redirect(302, '/sites');
    }

    const res = await authApi(token, '/api/v1/sites');
    const sites: Record<string, unknown>[] = res.ok ? await res.json() : [];

    return { sites };
};
