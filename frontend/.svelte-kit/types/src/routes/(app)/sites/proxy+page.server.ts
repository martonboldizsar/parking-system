// @ts-nocheck
import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { authApi, AUTH_COOKIE } from '$lib/api';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token, sites, role } = await parent();
    if (role === 'visitor') {
        throw redirect(302, '/invitations');
    }
    if (role === 'user') {
        throw redirect(302, '/mysites');
    }

    const selectedSiteId = url.searchParams.get('site_id') ?? '';

    let gates: Record<string, unknown>[] = [];
    if (selectedSiteId) {
        const res = await authApi(token, `/api/v1/gates?site_id=${selectedSiteId}`);
        gates = res.ok ? await res.json() : [];
    }

    return { gates, selectedSiteId };
};

export const actions = {
    createSite: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        const { roleFromJWT } = await import('$lib/roles');
        if (roleFromJWT(token) !== 'admin') return fail(403, { error: 'Forbidden' });

        const fd = await request.formData();
        const name = String(fd.get('name') ?? '');
        const description = String(fd.get('description') ?? '');
        const total_slots = Number(fd.get('total_slots') ?? 0);

        if (!name) return fail(400, { error: 'Name is required' });
        if (Number.isNaN(total_slots) || total_slots < 0) return fail(400, { error: 'Total slots must be zero or positive' });

        const res = await authApi(token, '/api/v1/sites', {
            method: 'POST',
            body: JSON.stringify({ name, description, total_slots })
        });
        const body = await res.json();
        if (!res.ok) return fail(res.status, { error: body.error ?? 'Failed to create site' });
        return { ok: true, action: 'createSite', siteId: body.ID };
    },

    createGate: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        const { roleFromJWT } = await import('$lib/roles');
        if (roleFromJWT(token) !== 'site_manager') return fail(403, { error: 'Forbidden' });

        const fd = await request.formData();
        const site_id = String(fd.get('site_id') ?? '');
        const name = String(fd.get('name') ?? '');
        const unifi_door_id = String(fd.get('unifi_door_id') ?? '');
        const unifi_device_id = String(fd.get('unifi_device_id') ?? '');
        const direction = String(fd.get('direction') ?? 'entry');

        if (!site_id || !name || !unifi_door_id) {
            return fail(400, { error: 'Site, name and door ID are required' });
        }

        const res = await authApi(token, '/api/v1/gates', {
            method: 'POST',
            body: JSON.stringify({ site_id, name, unifi_door_id, unifi_device_id, direction })
        });
        const body = await res.json();
        if (!res.ok) return fail(res.status, { error: body.error ?? 'Failed to create gate' });
        return { ok: true, action: 'createGate' };
    },

    updateCapacity: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        const { roleFromJWT } = await import('$lib/roles');
        if (roleFromJWT(token) !== 'admin') return fail(403, { error: 'Forbidden' });

        const fd = await request.formData();
        const site_id = String(fd.get('site_id') ?? '');
        const total_slots = Number(fd.get('total_slots') ?? 0);
        if (!site_id) return fail(400, { error: 'Site ID is required' });
        if (Number.isNaN(total_slots) || total_slots < 0) return fail(400, { error: 'Total slots must be zero or positive' });

        const res = await authApi(token, `/api/v1/sites/${site_id}/capacity`, {
            method: 'PUT',
            body: JSON.stringify({ total_slots })
        });
        const body = await res.json().catch(() => ({}));
        if (!res.ok) return fail(res.status, { error: (body as any).error ?? 'Failed to update capacity' });
        return { ok: true, action: 'updateCapacity' };
    },

    simulateLpr: async ({ request }: import('./$types').RequestEvent) => {
        const fd = await request.formData();
        const license_plate = String(fd.get('license_plate') ?? '');
        const direction = String(fd.get('direction') ?? 'entry');
        const unifi_door_id = String(fd.get('unifi_door_id') ?? '');

        if (!license_plate || !unifi_door_id) {
            return fail(400, { error: 'Plate and door ID are required' });
        }

        const { api } = await import('$lib/api');
        const res = await api('/api/v1/dev/simulate/lpr', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ license_plate, direction, unifi_door_id })
        });
        const body = await res.json();
        if (!res.ok) return fail(res.status, { error: body.error ?? 'Simulation failed' });
        return { ok: true, action: 'simulateLpr', message: `LPR ${direction} event queued for ${license_plate}` };
    },

    unlockGate: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        const { roleFromJWT } = await import('$lib/roles');
        const role = roleFromJWT(token);
        if (role !== 'admin' && role !== 'operator') return fail(403, { error: 'Forbidden' });

        const fd = await request.formData();
        const id = String(fd.get('id') ?? '');
        const reason = String(fd.get('reason') ?? 'Manual override');

        const res = await authApi(token, `/api/v1/gates/${id}/unlock`, {
            method: 'POST',
            body: JSON.stringify({ reason })
        });
        const body = await res.json();
        if (!res.ok) return fail(res.status, { error: body.error ?? 'Failed to unlock gate' });
        return { ok: true, action: 'unlockGate' };
    }
};
;null as any as Actions;