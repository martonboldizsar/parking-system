import { i as authApi } from "../../../../chunks/api2.js";
//#region src/routes/(app)/audit/+page.server.ts
var load = async ({ parent, url }) => {
	const { token } = await parent();
	const filterEntity = url.searchParams.get("entity") ?? "";
	const filterEvent = url.searchParams.get("event") ?? "";
	const filterSearch = url.searchParams.get("q") ?? "";
	const res = await authApi(token, "/api/v1/audit");
	let audit = res.ok ? await res.json() : [];
	if (filterEntity) audit = audit.filter((e) => e.EntityType === filterEntity);
	if (filterEvent) audit = audit.filter((e) => e.EventType === filterEvent);
	if (filterSearch) {
		const q = filterSearch.toLowerCase();
		audit = audit.filter((e) => String(e.EntityType ?? "").toLowerCase().includes(q) || String(e.EventType ?? "").toLowerCase().includes(q) || String(e.SourceSystem ?? "").toLowerCase().includes(q));
	}
	const entityTypes = [...new Set(audit.map((e) => e.EntityType))].filter(Boolean).sort();
	const eventTypes = [...new Set(audit.map((e) => e.EventType))].filter(Boolean).sort();
	return {
		audit,
		entityTypes,
		eventTypes,
		filters: {
			entity: filterEntity,
			event: filterEvent,
			q: filterSearch
		}
	};
};
//#endregion
export { load };
