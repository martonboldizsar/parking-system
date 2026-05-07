import { n as AUTH_COOKIE, r as api } from "../../../chunks/api2.js";
import { fail, redirect } from "@sveltejs/kit";
//#region src/routes/login/+page.server.ts
var load = ({ cookies }) => {
	if (cookies.get("parking_token")) throw redirect(302, "/dashboard");
	return {};
};
var actions = { default: async ({ request, cookies }) => {
	const fd = await request.formData();
	const email = String(fd.get("email") ?? "");
	const password = String(fd.get("password") ?? "");
	if (!email || !password) return fail(400, { error: "Email and password are required" });
	const res = await api("/api/v1/auth/login", {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify({
			email,
			password
		})
	});
	const body = await res.json();
	if (!res.ok || !body.token) return fail(401, { error: body.error ?? "Invalid credentials" });
	cookies.set(AUTH_COOKIE, body.token, {
		httpOnly: true,
		sameSite: "lax",
		path: "/",
		maxAge: 3600 * 24
	});
	throw redirect(302, "/dashboard");
} };
//#endregion
export { actions, load };
