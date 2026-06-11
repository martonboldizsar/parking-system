// @ts-nocheck
import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { authApi, AUTH_COOKIE } from '$lib/api';
import { roleFromJWT } from '$lib/roles';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token } = await parent();

    const filterStatus = url.searchParams.get('status') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const filterSearch = url.searchParams.get('q') ?? '';

    let invitations: Record<string, unknown>[] = [];
    if (filterSite) {
        const res = await authApi(token, '/api/v1/invitations');
        invitations = res.ok ? await res.json() : [];

        if (filterStatus) invitations = invitations.filter((i: any) => i.Status === filterStatus);
        if (filterSite) invitations = invitations.filter((i: any) => i.SiteID === filterSite);
        if (filterSearch) {
            const q = filterSearch.toLowerCase();
            invitations = invitations.filter((i: any) =>
                String(i.LicensePlate ?? '').toLowerCase().includes(q) ||
                String(i.VisitorName ?? '').toLowerCase().includes(q) ||
                String(i.VisitorEmail ?? '').toLowerCase().includes(q)
            );
        }
    }

    return { invitations, filters: { status: filterStatus, site_id: filterSite, q: filterSearch } };
};

export const actions = {
    revoke: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        if (roleFromJWT(token) === 'visitor') return fail(403, { error: 'Visitors cannot revoke invitations' });

        const fd = await request.formData();
        const id = String(fd.get('id') ?? '');

        const res = await authApi(token, `/api/v1/invitations/${id}`, { method: 'DELETE' });
        if (!res.ok && res.status !== 204) {
            const body = await res.json().catch(() => ({}));
            return fail(res.status, { error: (body as any).error ?? 'Failed to revoke invitation' });
        }
        return { ok: true };
    },

    create: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        if (roleFromJWT(token) === 'visitor') return fail(403, { error: 'Visitors cannot create invitations' });

        const fd = await request.formData();
        const site_id = String(fd.get('site_id') ?? '');
        const license_plate = String(fd.get('license_plate') ?? '');
        const visitor_name = String(fd.get('visitor_name') ?? '').trim();
        const visitor_email = String(fd.get('visitor_email') ?? '').trim();
        const valid_from_input = String(fd.get('valid_from') ?? '');
        const valid_until_input = String(fd.get('valid_until') ?? '');

        if (!site_id || !license_plate || !visitor_email || !valid_from_input || !valid_until_input) {
            return fail(400, { error: 'All fields are required' });
        }

        const validFromDate = new Date(valid_from_input);
        const validUntilDate = new Date(valid_until_input);
        if (Number.isNaN(validFromDate.getTime()) || Number.isNaN(validUntilDate.getTime())) {
            return fail(400, { error: 'Invalid date/time value' });
        }
        if (validUntilDate <= validFromDate) {
            return fail(400, { error: 'Valid until must be after valid from' });
        }

        const valid_from = validFromDate.toISOString();
        const valid_until = validUntilDate.toISOString();

        const res = await authApi(token, '/api/v1/invitations', {
            method: 'POST',
            body: JSON.stringify({ site_id, license_plate, visitor_name, visitor_email, valid_from, valid_until })
        });
        const body = await res.json();
        if (!res.ok) return fail(res.status, { error: body.error ?? 'Failed to create invitation' });
        return { ok: true, token: body.Token, message: `Invitation created — token: ${body.Token}` };
    }
};
;null as any as Actions;