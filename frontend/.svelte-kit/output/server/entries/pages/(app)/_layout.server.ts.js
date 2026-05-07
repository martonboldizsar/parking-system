import { i as authApi, n as AUTH_COOKIE } from "../../../chunks/api2.js";
import { redirect } from "@sveltejs/kit";
//#region src/routes/(app)/+layout.server.ts
var load = async ({ cookies, url }) => {
	const token = cookies.get(AUTH_COOKIE);
	if (!token) throw redirect(302, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	const sitesRes = await authApi(token, "/api/v1/sites");
	return {
		token,
		sites: sitesRes.ok ? await sitesRes.json() : []
	};
};
//#endregion
export { load };
