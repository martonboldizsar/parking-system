import { redirect } from "@sveltejs/kit";
//#region src/routes/+page.server.ts
var load = () => {
	throw redirect(302, "/dashboard");
};
//#endregion
export { load };
