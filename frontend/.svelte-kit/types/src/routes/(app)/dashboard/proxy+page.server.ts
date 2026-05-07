// @ts-nocheck
import type { PageServerLoad } from './$types';
import { authApi } from '$lib/api';

export const load = async ({ parent }: Parameters<PageServerLoad>[0]) => {
    const { token } = await parent();

    const [sessionsRes, bookingsRes, invitationsRes, auditRes, healthRes] = await Promise.all([
        authApi(token, '/api/v1/sessions'),
        authApi(token, '/api/v1/bookings'),
        authApi(token, '/api/v1/invitations'),
        authApi(token, '/api/v1/audit'),
        fetch((process.env.API_BASE_URL ?? 'http://localhost:8080') + '/health')
    ]);

    const sessions: Record<string, unknown>[] = sessionsRes.ok ? await sessionsRes.json() : [];
    const bookings: Record<string, unknown>[] = bookingsRes.ok ? await bookingsRes.json() : [];
    const invitations: Record<string, unknown>[] = invitationsRes.ok ? await invitationsRes.json() : [];
    const audit: Record<string, unknown>[] = auditRes.ok ? await auditRes.json() : [];
    const health: Record<string, unknown> = healthRes.ok ? await healthRes.json() : { status: 'down' };

    return { sessions, bookings, invitations, audit, health };
};
