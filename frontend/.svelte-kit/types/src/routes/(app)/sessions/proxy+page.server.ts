// @ts-nocheck
import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { authApi } from '$lib/api';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token, role } = await parent();
    if (role === 'visitor') {
        throw redirect(302, '/invitations');
    }

    const filterStatus = url.searchParams.get('status') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const filterFrom = url.searchParams.get('from') ?? '';
    const filterTo = url.searchParams.get('to') ?? '';

    let sessions: Record<string, unknown>[] = [];
    if (filterSite) {
        const res = await authApi(token, '/api/v1/sessions');
        sessions = res.ok ? await res.json() : [];

        if (filterStatus) sessions = sessions.filter((s: any) => s.Status === filterStatus);
        if (filterSite) sessions = sessions.filter((s: any) => s.SiteID === filterSite);
        if (filterFrom) sessions = sessions.filter((s: any) => new Date(s.EntryAt as string) >= new Date(filterFrom));
        if (filterTo) sessions = sessions.filter((s: any) => new Date(s.EntryAt as string) <= new Date(filterTo + 'T23:59:59'));
    }

    return { role, sessions, filters: { status: filterStatus, site_id: filterSite, from: filterFrom, to: filterTo } };
};

export const actions = {
    endSession: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const { AUTH_COOKIE } = await import('$lib/api');
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });

        const fd = await request.formData();
        const id = String(fd.get('id') ?? '');

        const res = await authApi(token, `/api/v1/sessions/${id}/end`, { method: 'PATCH' });
        if (!res.ok) {
            const body = await res.json();
            return fail(res.status, { error: body.error ?? 'Failed to end session' });
        }
        return { ok: true };
    }
};
;null as any as Actions;