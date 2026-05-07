import { L as attr, R as clsx, i as ensure_array_like, n as attr_class, s as stringify, z as escape_html } from "../../../chunks/dev.js";
import { t as page } from "../../../chunks/state.js";
//#region src/routes/(app)/+layout.svelte
function _layout($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { data, children } = $$props;
		const nav = [
			{
				href: "/dashboard",
				label: "Dashboard",
				icon: "ri-dashboard-line"
			},
			{
				href: "/sessions",
				label: "Sessions",
				icon: "ri-car-line"
			},
			{
				href: "/bookings",
				label: "Bookings",
				icon: "ri-calendar-check-line"
			},
			{
				href: "/invitations",
				label: "Invitations",
				icon: "ri-mail-send-line"
			},
			{
				href: "/sites",
				label: "Sites & Gates",
				icon: "ri-map-pin-line"
			},
			{
				href: "/audit",
				label: "Audit Log",
				icon: "ri-history-line"
			}
		];
		function isActive(href) {
			return page.url.pathname === href || page.url.pathname.startsWith(href + "/");
		}
		$$renderer.push(`<div class="flex h-screen bg-slate-100 overflow-hidden"><aside class="hidden lg:flex w-56 flex-col flex-shrink-0 bg-slate-900 text-white"><div class="px-5 py-5 border-b border-slate-700/60"><div class="flex items-center gap-2.5"><i class="ri-parking-box-fill text-cyan-400 text-2xl leading-none"></i> <span class="font-semibold text-lg tracking-tight">ParkingOS</span></div></div> <nav class="flex-1 px-3 py-4 space-y-0.5 overflow-y-auto"><!--[-->`);
		const each_array = ensure_array_like(nav);
		for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
			let item = each_array[$$index];
			$$renderer.push(`<a${attr("href", item.href)}${attr_class(`flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors ${stringify(isActive(item.href) ? "bg-cyan-600 text-white" : "text-slate-400 hover:text-white hover:bg-slate-800")}`)}><i${attr_class(`${stringify(item.icon)} text-base w-4 text-center`)}></i> ${escape_html(item.label)}</a>`);
		}
		$$renderer.push(`<!--]--></nav> <div class="px-3 py-4 border-t border-slate-700/60"><form method="POST" action="/logout"><button type="submit" class="flex items-center gap-3 px-3 py-2 w-full rounded-lg text-sm text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"><i class="ri-logout-box-r-line text-base w-4 text-center"></i> Sign out</button></form></div></aside> <div class="flex flex-col flex-1 min-w-0"><header class="lg:hidden flex items-center justify-between bg-slate-900 text-white px-4 py-3 flex-shrink-0"><div class="flex items-center gap-2"><i class="ri-parking-box-fill text-cyan-400 text-xl"></i> <span class="font-semibold">ParkingOS</span></div> <button aria-label="Toggle navigation menu" class="text-xl p-1"><i${attr_class(clsx("ri-menu-line"))}></i></button></header> `);
		$$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> <main class="flex-1 overflow-y-auto">`);
		children($$renderer);
		$$renderer.push(`<!----></main></div></div>`);
	});
}
//#endregion
export { _layout as default };
