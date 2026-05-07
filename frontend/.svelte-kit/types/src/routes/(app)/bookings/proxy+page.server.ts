// @ts-nocheck
import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { authApi, AUTH_COOKIE } from '$lib/api';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token } = await parent();

    const filterStatus = url.searchParams.get('status') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const filterFrom = url.searchParams.get('from') ?? '';
    const filterTo = url.searchParams.get('to') ?? '';
    const filterSearch = url.searchParams.get('q') ?? '';

    const res = await authApi(token, '/api/v1/bookings');
    let bookings: Record<string, unknown>[] = res.ok ? await res.json() : [];

    if (filterStatus) bookings = bookings.filter((b: any) => b.Status === filterStatus);
    if (filterSite) bookings = bookings.filter((b: any) => b.SiteID === filterSite);
    if (filterSearch) bookings = bookings.filter((b: any) =>
        String(b.SpotLabel ?? '').toLowerCase().includes(filterSearch.toLowerCase()) ||
        String(b.VehicleID ?? '').toLowerCase().includes(filterSearch.toLowerCase())
    );
    if (filterFrom) bookings = bookings.filter((b: any) => new Date(b.StartAt as string) >= new Date(filterFrom));
    if (filterTo) bookings = bookings.filter((b: any) => new Date(b.StartAt as string) <= new Date(filterTo + 'T23:59:59'));

    return { bookings, filters: { status: filterStatus, site_id: filterSite, from: filterFrom, to: filterTo, q: filterSearch } };
};

export const actions = {
    cancel: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });

        const fd = await request.formData();
        const id = String(fd.get('id') ?? '');

        const res = await authApi(token, `/api/v1/bookings/${id}`, { method: 'DELETE' });
        if (!res.ok && res.status !== 204) {
            const body = await res.json().catch(() => ({}));
            return fail(res.status, { error: (body as any).error ?? 'Failed to cancel booking' });
        }
        return { ok: true };
    }
};
;null as any as Actions;