import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent }) => {
    const { role } = await parent();

    if (role === 'visitor') {
        throw redirect(302, '/invitations');
    }

    throw redirect(302, '/dashboard');
};
