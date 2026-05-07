import { redirect } from "@sveltejs/kit";
//#region src/routes/logout/+server.ts
var POST = ({ cookies }) => {
	cookies.delete("parking_token", { path: "/" });
	throw redirect(302, "/login");
};
//#endregion
export { POST };
