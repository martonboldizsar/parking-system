// @ts-nocheck
import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load = () => {
    throw redirect(302, '/dashboard');
};
;null as any as PageServerLoad;