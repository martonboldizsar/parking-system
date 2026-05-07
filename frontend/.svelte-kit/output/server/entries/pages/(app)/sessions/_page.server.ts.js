import { i as authApi } from "../../../../chunks/api2.js";
import { fail } from "@sveltejs/kit";
//#region src/routes/(app)/sessions/+page.server.ts
var load = async ({ parent, url }) => {
	const { token } = await parent();
	const filterStatus = url.searchParams.get("status") ?? "";
	const filterSite = url.searchParams.get("site_id") ?? "";
	const filterFrom = url.searchParams.get("from") ?? "";
	const filterTo = url.searchParams.get("to") ?? "";
	const res = await authApi(token, "/api/v1/sessions");
	let sessions = res.ok ? await res.json() : [];
	if (filterStatus) sessions = sessions.filter((s) => s.Status === filterStatus);
	if (filterSite) sessions = sessions.filter((s) => s.SiteID === filterSite);
	if (filterFrom) sessions = sessions.filter((s) => new Date(s.EntryAt) >= new Date(filterFrom));
	if (filterTo) sessions = sessions.filter((s) => new Date(s.EntryAt) <= /* @__PURE__ */ new Date(filterTo + "T23:59:59"));
	return {
		sessions,
		filters: {
			status: filterStatus,
			site_id: filterSite,
			from: filterFrom,
			to: filterTo
		}
	};
};
var actions = { endSession: async ({ request, cookies }) => {
	const { AUTH_COOKIE } = await import("../../../../chunks/api.js");
	const token = cookies.get(AUTH_COOKIE);
	if (!token) return fail(401, { error: "Not authenticated" });
	const fd = await request.formData();
	const res = await authApi(token, `/api/v1/sessions/${String(fd.get("id") ?? "")}/end`, { method: "PATCH" });
	if (!res.ok) {
		const body = await res.json();
		return fail(res.status, { error: body.error ?? "Failed to end session" });
	}
	return { ok: true };
} };
//#endregion
export { actions, load };
