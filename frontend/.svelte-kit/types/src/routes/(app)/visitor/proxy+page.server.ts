// @ts-nocheck
import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load = async ({ parent }: Parameters<PageServerLoad>[0]) => {
    const { role } = await parent();

    if (role === 'visitor') {
        throw redirect(302, '/invitations');
    }

    throw redirect(302, '/dashboard');
};
