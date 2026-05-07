import { i as authApi } from "../../../../chunks/api2.js";
//#region src/routes/(app)/dashboard/+page.server.ts
var load = async ({ parent }) => {
	const { token } = await parent();
	const [sessionsRes, bookingsRes, invitationsRes, auditRes, healthRes] = await Promise.all([
		authApi(token, "/api/v1/sessions"),
		authApi(token, "/api/v1/bookings"),
		authApi(token, "/api/v1/invitations"),
		authApi(token, "/api/v1/audit"),
		fetch((process.env.API_BASE_URL ?? "http://localhost:8080") + "/health")
	]);
	return {
		sessions: sessionsRes.ok ? await sessionsRes.json() : [],
		bookings: bookingsRes.ok ? await bookingsRes.json() : [],
		invitations: invitationsRes.ok ? await invitationsRes.json() : [],
		audit: auditRes.ok ? await auditRes.json() : [],
		health: healthRes.ok ? await healthRes.json() : { status: "down" }
	};
};
//#endregion
export { load };
