// @ts-nocheck
import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { authApi, AUTH_COOKIE } from '$lib/api';
import { roleFromJWT } from '$lib/roles';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token, sites, role } = await parent();
    if (role === 'visitor') {
        throw redirect(302, '/invitations');
    }

    const filterStatus = url.searchParams.get('status') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const metricsSite = url.searchParams.get('metrics_site_id') ?? '';
    const filterFrom = url.searchParams.get('from') ?? '';
    const filterTo = url.searchParams.get('to') ?? '';
    const filterSearch = url.searchParams.get('q') ?? '';

    const selectedSiteId = metricsSite || filterSite || '';
    const now = new Date();
    const fromISO = filterFrom
        ? new Date(`${filterFrom}T00:00:00`).toISOString()
        : now.toISOString();
    const untilISO = filterTo
        ? new Date(`${filterTo}T23:59:59`).toISOString()
        : new Date(now.getTime() + 24 * 60 * 60 * 1000).toISOString();

    let bookings: Record<string, unknown>[] = [];
    if (filterSite) {
        const res = await authApi(token, '/api/v1/bookings');
        bookings = res.ok ? await res.json() : [];

        if (filterStatus) bookings = bookings.filter((b: any) => b.Status === filterStatus);
        if (filterSite) bookings = bookings.filter((b: any) => b.SiteID === filterSite);
        if (filterSearch) bookings = bookings.filter((b: any) =>
            String(b.SpotLabel ?? '').toLowerCase().includes(filterSearch.toLowerCase()) ||
            String(b.LicensePlate ?? '').toLowerCase().includes(filterSearch.toLowerCase())
        );
        if (filterFrom) bookings = bookings.filter((b: any) => new Date(b.StartAt as string) >= new Date(filterFrom));
        if (filterTo) bookings = bookings.filter((b: any) => new Date(b.StartAt as string) <= new Date(filterTo + 'T23:59:59'));
    }

    let slotMetrics: Record<string, unknown> | null = null;
    if (selectedSiteId) {
        const metricsRes = await authApi(
            token,
            `/api/v1/sites/${selectedSiteId}/slot-metrics?from=${encodeURIComponent(fromISO)}&until=${encodeURIComponent(untilISO)}`
        );
        slotMetrics = metricsRes.ok ? await metricsRes.json() : null;
    }

    return {
        role,
        bookings,
        slotMetrics,
        selectedSiteId,
        filters: {
            status: filterStatus,
            site_id: filterSite,
            metrics_site_id: metricsSite,
            from: filterFrom,
            to: filterTo,
            q: filterSearch
        }
    };
};

export const actions = {
    create: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        if (roleFromJWT(token) === 'visitor') return fail(403, { error: 'Visitors cannot create bookings' });

        const fd = await request.formData();
        const site_id = String(fd.get('site_id') ?? '');
        const license_plate = String(fd.get('license_plate') ?? '').trim();
        const spot_label = String(fd.get('spot_label') ?? '').trim();
        const start_at = String(fd.get('start_at') ?? '');
        const end_at = String(fd.get('end_at') ?? '');

        if (!site_id || !license_plate || !start_at || !end_at) {
            return fail(400, { error: 'Site, plate, start and end are required' });
        }

        const startISO = new Date(start_at).toISOString();
        const endISO = new Date(end_at).toISOString();
        if (Number.isNaN(new Date(startISO).getTime()) || Number.isNaN(new Date(endISO).getTime())) {
            return fail(400, { error: 'Invalid date values' });
        }

        const res = await authApi(token, '/api/v1/bookings', {
            method: 'POST',
            body: JSON.stringify({ site_id, license_plate, spot_label, start_at: startISO, end_at: endISO })
        });
        const body = await res.json().catch(() => ({}));
        if (!res.ok) {
            return fail(res.status, { error: (body as any).error ?? 'Failed to create booking' });
        }
        return { ok: true, action: 'create' };
    },

    cancel: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        if (roleFromJWT(token) === 'visitor') return fail(403, { error: 'Visitors cannot cancel bookings' });

        const fd = await request.formData();
        const id = String(fd.get('id') ?? '');

        const res = await authApi(token, `/api/v1/bookings/${id}`, { method: 'DELETE' });
        if (!res.ok && res.status !== 204) {
            const body = await res.json().catch(() => ({}));
            return fail(res.status, { error: (body as any).error ?? 'Failed to cancel booking' });
        }
        return { ok: true, action: 'cancel' };
    },

    updatePlate: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });

        const role = roleFromJWT(token);
        if (role !== 'admin' && role !== 'site_manager' && role !== 'user') {
            return fail(403, { error: 'Only admin, site managers, and users can update user vehicle plates' });
        }

        const fd = await request.formData();
        const vehicle_id = String(fd.get('vehicle_id') ?? '');
        const license_plate = String(fd.get('license_plate') ?? '').trim();

        if (!vehicle_id || !license_plate) {
            return fail(400, { error: 'Vehicle and new plate are required' });
        }

        const res = await authApi(token, `/api/v1/people/vehicles/${vehicle_id}/license-plate`, {
            method: 'PATCH',
            body: JSON.stringify({ license_plate })
        });
        const body = await res.json().catch(() => ({}));
        if (!res.ok) {
            return fail(res.status, { error: (body as any).error ?? 'Failed to update license plate' });
        }
        return { ok: true, action: 'updatePlate' };
    }
};
;null as any as Actions;