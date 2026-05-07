import { L as attr, a as head, z as escape_html } from "../../../chunks/dev.js";
//#region src/routes/login/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { form } = $$props;
		let email = "admin@example.com";
		let password = "";
		head("1x05zx6", $$renderer, ($$renderer) => {
			$$renderer.title(($$renderer) => {
				$$renderer.push(`<title>Sign in — ParkingOS</title>`);
			});
		});
		$$renderer.push(`<div class="min-h-screen flex items-center justify-center bg-slate-100 px-4"><div class="w-full max-w-sm"><div class="mb-8 text-center"><i class="ri-parking-box-fill text-5xl text-cyan-600"></i> <h1 class="mt-3 text-2xl font-semibold text-slate-900">ParkingOS</h1> <p class="mt-1 text-sm text-slate-500">Sign in to the admin console</p></div> <form method="POST" class="bg-white rounded-2xl shadow-sm border p-8 space-y-4">`);
		if (form?.error) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"><i class="ri-error-warning-line mr-1"></i>${escape_html(form.error)}</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> <div><label for="login-email" class="block text-sm font-medium text-slate-700 mb-1">Email</label> <input id="login-email" name="email" type="email"${attr("value", email)} required="" autocomplete="email" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <div><label for="login-password" class="block text-sm font-medium text-slate-700 mb-1">Password</label> <input id="login-password" name="password" type="password"${attr("value", password)} required="" autocomplete="current-password" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <button type="submit" class="w-full rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-medium text-white hover:bg-slate-800 transition-colors">Sign in</button></form> <p class="mt-4 text-center text-xs text-slate-400">Default: admin@example.com · run <code class="font-mono bg-slate-200 px-1 rounded">make seed</code> to create admin user</p></div></div>`);
	});
}
//#endregion
export { _page as default };
