// @ts-nocheck
import type { PageServerLoad } from './$types';
import { authApi } from '$lib/api';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token } = await parent();

    const filterEntity = url.searchParams.get('entity') ?? '';
    const filterEvent = url.searchParams.get('event') ?? '';
    const filterSearch = url.searchParams.get('q') ?? '';

    const res = await authApi(token, '/api/v1/audit');
    let audit: Record<string, unknown>[] = res.ok ? await res.json() : [];

    if (filterEntity) audit = audit.filter((e: any) => e.EntityType === filterEntity);
    if (filterEvent) audit = audit.filter((e: any) => e.EventType === filterEvent);
    if (filterSearch) {
        const q = filterSearch.toLowerCase();
        audit = audit.filter((e: any) =>
            String(e.EntityType ?? '').toLowerCase().includes(q) ||
            String(e.EventType ?? '').toLowerCase().includes(q) ||
            String(e.SourceSystem ?? '').toLowerCase().includes(q)
        );
    }

    // Collect unique entity types and event types for filter dropdowns
    const entityTypes = [...new Set(audit.map((e: any) => e.EntityType as string))].filter(Boolean).sort();
    const eventTypes = [...new Set(audit.map((e: any) => e.EventType as string))].filter(Boolean).sort();

    return { audit, entityTypes, eventTypes, filters: { entity: filterEntity, event: filterEvent, q: filterSearch } };
};
