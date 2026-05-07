import { i as authApi, n as AUTH_COOKIE } from "../../../../chunks/api2.js";
import { fail } from "@sveltejs/kit";
//#region src/routes/(app)/bookings/+page.server.ts
var load = async ({ parent, url }) => {
	const { token } = await parent();
	const filterStatus = url.searchParams.get("status") ?? "";
	const filterSite = url.searchParams.get("site_id") ?? "";
	const filterFrom = url.searchParams.get("from") ?? "";
	const filterTo = url.searchParams.get("to") ?? "";
	const filterSearch = url.searchParams.get("q") ?? "";
	const res = await authApi(token, "/api/v1/bookings");
	let bookings = res.ok ? await res.json() : [];
	if (filterStatus) bookings = bookings.filter((b) => b.Status === filterStatus);
	if (filterSite) bookings = bookings.filter((b) => b.SiteID === filterSite);
	if (filterSearch) bookings = bookings.filter((b) => String(b.SpotLabel ?? "").toLowerCase().includes(filterSearch.toLowerCase()) || String(b.VehicleID ?? "").toLowerCase().includes(filterSearch.toLowerCase()));
	if (filterFrom) bookings = bookings.filter((b) => new Date(b.StartAt) >= new Date(filterFrom));
	if (filterTo) bookings = bookings.filter((b) => new Date(b.StartAt) <= /* @__PURE__ */ new Date(filterTo + "T23:59:59"));
	return {
		bookings,
		filters: {
			status: filterStatus,
			site_id: filterSite,
			from: filterFrom,
			to: filterTo,
			q: filterSearch
		}
	};
};
var actions = { cancel: async ({ request, cookies }) => {
	const token = cookies.get(AUTH_COOKIE);
	if (!token) return fail(401, { error: "Not authenticated" });
	const fd = await request.formData();
	const res = await authApi(token, `/api/v1/bookings/${String(fd.get("id") ?? "")}`, { method: "DELETE" });
	if (!res.ok && res.status !== 204) {
		const body = await res.json().catch(() => ({}));
		return fail(res.status, { error: body.error ?? "Failed to cancel booking" });
	}
	return { ok: true };
} };
//#endregion
export { actions, load };
