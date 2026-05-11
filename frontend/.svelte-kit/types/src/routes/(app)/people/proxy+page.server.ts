// @ts-nocheck
import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { authApi } from '$lib/api';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token, role } = await parent();
    if (role !== 'admin' && role !== 'site_manager') {
        throw redirect(302, '/sessions');
    }

    const filterName = url.searchParams.get('name') ?? '';
    const filterPlate = url.searchParams.get('license_plate') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const filterStatus = url.searchParams.get('status') ?? '';
    const filterFrom = url.searchParams.get('from') ?? '';
    const filterTo = url.searchParams.get('to') ?? '';

    const params = new URLSearchParams();
    if (filterName) params.set('name', filterName);
    if (filterPlate) params.set('license_plate', filterPlate);
    if (filterSite) params.set('site_id', filterSite);
    if (filterStatus) params.set('status', filterStatus);
    if (filterFrom) params.set('from', new Date(`${filterFrom}T00:00:00Z`).toISOString());
    if (filterTo) params.set('until', new Date(`${filterTo}T23:59:59Z`).toISOString());

    const query = params.toString();
    const path = query ? `/api/v1/people?${query}` : '/api/v1/people';

    const res = await authApi(token, path);
    const people: Record<string, unknown>[] = res.ok ? await res.json() : [];

    return {
        role,
        people,
        filters: {
            name: filterName,
            license_plate: filterPlate,
            site_id: filterSite,
            status: filterStatus,
            from: filterFrom,
            to: filterTo
        }
    };
};
