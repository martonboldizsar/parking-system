//#region src/lib/api.ts
var API_BASE_URL = process.env.API_BASE_URL ?? "http://localhost:8080";
var AUTH_COOKIE = "parking_token";
async function api(path, init) {
	return fetch(`${API_BASE_URL}${path}`, init);
}
async function authApi(token, path, init) {
	return api(path, {
		...init,
		headers: {
			"Content-Type": "application/json",
			Authorization: `Bearer ${token}`,
			...init?.headers ?? {}
		}
	});
}
//#endregion
export { authApi as i, AUTH_COOKIE as n, api as r, API_BASE_URL as t };
