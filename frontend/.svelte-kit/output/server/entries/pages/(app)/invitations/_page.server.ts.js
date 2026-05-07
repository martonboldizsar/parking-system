import { i as authApi, n as AUTH_COOKIE } from "../../../../chunks/api2.js";
import { fail } from "@sveltejs/kit";
//#region src/routes/(app)/invitations/+page.server.ts
var load = async ({ parent, url }) => {
	const { token } = await parent();
	const filterStatus = url.searchParams.get("status") ?? "";
	const filterSite = url.searchParams.get("site_id") ?? "";
	const filterSearch = url.searchParams.get("q") ?? "";
	const res = await authApi(token, "/api/v1/invitations");
	let invitations = res.ok ? await res.json() : [];
	if (filterStatus) invitations = invitations.filter((i) => i.Status === filterStatus);
	if (filterSite) invitations = invitations.filter((i) => i.SiteID === filterSite);
	if (filterSearch) {
		const q = filterSearch.toLowerCase();
		invitations = invitations.filter((i) => String(i.LicensePlate ?? "").toLowerCase().includes(q) || String(i.VisitorName ?? "").toLowerCase().includes(q) || String(i.VisitorEmail ?? "").toLowerCase().includes(q));
	}
	return {
		invitations,
		filters: {
			status: filterStatus,
			site_id: filterSite,
			q: filterSearch
		}
	};
};
var actions = {
	revoke: async ({ request, cookies }) => {
		const token = cookies.get(AUTH_COOKIE);
		if (!token) return fail(401, { error: "Not authenticated" });
		const fd = await request.formData();
		const res = await authApi(token, `/api/v1/invitations/${String(fd.get("id") ?? "")}`, { method: "DELETE" });
		if (!res.ok && res.status !== 204) {
			const body = await res.json().catch(() => ({}));
			return fail(res.status, { error: body.error ?? "Failed to revoke invitation" });
		}
		return { ok: true };
	},
	create: async ({ request, cookies }) => {
		const token = cookies.get(AUTH_COOKIE);
		if (!token) return fail(401, { error: "Not authenticated" });
		const fd = await request.formData();
		const site_id = String(fd.get("site_id") ?? "");
		const license_plate = String(fd.get("license_plate") ?? "");
		const valid_from = String(fd.get("valid_from") ?? "");
		const valid_until = String(fd.get("valid_until") ?? "");
		if (!site_id || !license_plate || !valid_from || !valid_until) return fail(400, { error: "All fields are required" });
		const res = await authApi(token, "/api/v1/invitations", {
			method: "POST",
			body: JSON.stringify({
				site_id,
				license_plate,
				valid_from,
				valid_until
			})
		});
		const body = await res.json();
		if (!res.ok) return fail(res.status, { error: body.error ?? "Failed to create invitation" });
		return {
			ok: true,
			token: body.Token,
			message: `Invitation created — token: ${body.Token}`
		};
	}
};
//#endregion
export { actions, load };
