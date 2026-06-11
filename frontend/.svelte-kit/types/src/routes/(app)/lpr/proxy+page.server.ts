// @ts-nocheck
import type { PageServerLoad } from './$types';
import { error, redirect } from '@sveltejs/kit';
import { authApi } from '$lib/api';

type LprOutcome = 'opened' | 'denied' | 'open_failed';

type LprRecord = {
    occurredAt: string;
    plate: string;
    outcome: LprOutcome;
    reason: string;
    sourceEventType: string;
    sourceSystem: string;
    entityID: string;
    eventID: string;
};

function toLprRecord(ev: any): LprRecord | null {
    const payload = (ev?.Payload ?? {}) as Record<string, unknown>;
    const eventType = String(ev?.EventType ?? '');
    const sourceSystem = String(ev?.SourceSystem ?? '');

    if (eventType === 'session.started' && (sourceSystem === 'unifi' || sourceSystem === 'unifi-access' || sourceSystem === 'unifi-sync')) {
        return {
            occurredAt: String(ev?.OccurredAt ?? ''),
            plate: String(payload.license_plate ?? ''),
            outcome: 'opened',
            reason: 'authorized',
            sourceEventType: eventType,
            sourceSystem,
            entityID: String(ev?.EntityID ?? ''),
            eventID: String(payload.event_id ?? '')
        };
    }

    if (eventType === 'gate.entry_denied') {
        return {
            occurredAt: String(ev?.OccurredAt ?? ''),
            plate: String(payload.license_plate ?? ''),
            outcome: 'denied',
            reason: String(payload.reason ?? 'not_authorized'),
            sourceEventType: eventType,
            sourceSystem,
            entityID: String(ev?.EntityID ?? ''),
            eventID: String(payload.event_id ?? '')
        };
    }

    if (eventType === 'gate.unlock_failed' && String(payload.reason ?? '') === 'auto_lpr_entry_allowed') {
        return {
            occurredAt: String(ev?.OccurredAt ?? ''),
            plate: String(payload.license_plate ?? ''),
            outcome: 'open_failed',
            reason: String(payload.error ?? 'controller_unlock_failed'),
            sourceEventType: eventType,
            sourceSystem,
            entityID: String(ev?.EntityID ?? ''),
            eventID: String(payload.event_id ?? '')
        };
    }

    return null;
}

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token, role } = await parent();

    if (role !== 'admin') {
        throw redirect(302, role === 'visitor' ? '/invitations' : '/dashboard');
    }

    const q = (url.searchParams.get('q') ?? '').trim().toLowerCase();
    const outcome = (url.searchParams.get('outcome') ?? '').trim();

    const res = await authApi(token, '/api/v1/audit');
    if (!res.ok) {
        if (res.status === 403) {
            throw error(403, 'Forbidden');
        }
        throw error(res.status, 'Failed to load LPR monitor data');
    }

    const audit: Record<string, unknown>[] = await res.json();
    let records: LprRecord[] = audit
        .map((ev) => toLprRecord(ev))
        .filter((rec): rec is LprRecord => rec !== null);

    if (outcome) {
        records = records.filter((r) => r.outcome === outcome);
    }

    if (q) {
        records = records.filter((r) =>
            r.plate.toLowerCase().includes(q) ||
            r.reason.toLowerCase().includes(q) ||
            r.sourceEventType.toLowerCase().includes(q) ||
            r.entityID.toLowerCase().includes(q)
        );
    }

    return {
        records,
        filters: { q: url.searchParams.get('q') ?? '', outcome }
    };
};