// @ts-nocheck
import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { authApi, AUTH_COOKIE } from '$lib/api';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token } = await parent();

    const filterStatus = url.searchParams.get('status') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const filterSearch = url.searchParams.get('q') ?? '';

    const res = await authApi(token, '/api/v1/invitations');
    let invitations: Record<string, unknown>[] = res.ok ? await res.json() : [];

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

    return { invitations, filters: { status: filterStatus, site_id: filterSite, q: filterSearch } };
};

export const actions = {
    revoke: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });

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

        const fd = await request.formData();
        const site_id = String(fd.get('site_id') ?? '');
        const license_plate = String(fd.get('license_plate') ?? '');
        const valid_from = String(fd.get('valid_from') ?? '');
        const valid_until = String(fd.get('valid_until') ?? '');

        if (!site_id || !license_plate || !valid_from || !valid_until) {
            return fail(400, { error: 'All fields are required' });
        }

        const res = await authApi(token, '/api/v1/invitations', {
            method: 'POST',
            body: JSON.stringify({ site_id, license_plate, valid_from, valid_until })
        });
        const body = await res.json();
        if (!res.ok) return fail(res.status, { error: body.error ?? 'Failed to create invitation' });
        return { ok: true, token: body.Token, message: `Invitation created — token: ${body.Token}` };
    }
};
;null as any as Actions;