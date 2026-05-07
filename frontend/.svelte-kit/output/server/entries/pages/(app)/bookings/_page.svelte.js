import { L as attr, a as head, i as ensure_array_like, n as attr_class, r as derived, s as stringify, z as escape_html } from "../../../../chunks/dev.js";
import { a as statusBadge, i as siteName, n as fmtDate, r as short, t as duration } from "../../../../chunks/utils2.js";
//#region src/routes/(app)/bookings/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { data, form } = $$props;
		let q = "";
		let status = "";
		let siteId = "";
		let from = "";
		let to = "";
		const total = derived(() => data.bookings.length);
		head("1o5yrdk", $$renderer, ($$renderer) => {
			$$renderer.title(($$renderer) => {
				$$renderer.push(`<title>Bookings — ParkingOS</title>`);
			});
		});
		$$renderer.push(`<div class="p-6 md:p-8 space-y-5"><div class="flex items-center justify-between"><div><h1 class="text-xl font-semibold text-slate-900">Bookings</h1> <p class="text-sm text-slate-500 mt-0.5">${escape_html(total())} result${escape_html(total() !== 1 ? "s" : "")}</p></div></div> `);
		if (form?.error) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"><i class="ri-error-warning-line mr-1"></i>${escape_html(form.error)}</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> <form method="GET" class="bg-white rounded-xl border shadow-sm p-4"><div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-3 items-end"><div class="col-span-2 md:col-span-1"><label for="bookings-search" class="block text-xs font-medium text-slate-600 mb-1">Search spot / vehicle</label> <input id="bookings-search" type="text" name="q"${attr("value", q)} placeholder="A-42 or vehicle ID…" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <div><label for="bookings-status" class="block text-xs font-medium text-slate-600 mb-1">Status</label> `);
		$$renderer.select({
			id: "bookings-status",
			name: "status",
			value: status,
			class: "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
		}, ($$renderer) => {
			$$renderer.option({ value: "" }, ($$renderer) => {
				$$renderer.push(`All`);
			});
			$$renderer.option({ value: "confirmed" }, ($$renderer) => {
				$$renderer.push(`Confirmed`);
			});
			$$renderer.option({ value: "cancelled" }, ($$renderer) => {
				$$renderer.push(`Cancelled`);
			});
			$$renderer.option({ value: "completed" }, ($$renderer) => {
				$$renderer.push(`Completed`);
			});
			$$renderer.option({ value: "no_show" }, ($$renderer) => {
				$$renderer.push(`No show`);
			});
		});
		$$renderer.push(`</div> <div><label for="bookings-site" class="block text-xs font-medium text-slate-600 mb-1">Site</label> `);
		$$renderer.select({
			id: "bookings-site",
			name: "site_id",
			value: siteId,
			class: "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
		}, ($$renderer) => {
			$$renderer.option({ value: "" }, ($$renderer) => {
				$$renderer.push(`All sites`);
			});
			$$renderer.push(`<!--[-->`);
			const each_array = ensure_array_like(data.sites);
			for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
				let site = each_array[$$index];
				$$renderer.option({ value: site.ID }, ($$renderer) => {
					$$renderer.push(`${escape_html(site.Name)}`);
				});
			}
			$$renderer.push(`<!--]-->`);
		});
		$$renderer.push(`</div> <div><label for="bookings-from" class="block text-xs font-medium text-slate-600 mb-1">Start from</label> <input id="bookings-from" type="date" name="from"${attr("value", from)} class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <div><label for="bookings-to" class="block text-xs font-medium text-slate-600 mb-1">Start to</label> <input id="bookings-to" type="date" name="to"${attr("value", to)} class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <div class="flex gap-2"><button type="submit" class="flex-1 rounded-lg bg-slate-900 px-3 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"><i class="ri-filter-line mr-1"></i>Filter</button> <a href="/bookings" class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors" title="Clear"><i class="ri-close-line"></i></a></div></div></form> <div class="bg-white rounded-xl border shadow-sm overflow-hidden"><div class="overflow-x-auto"><table class="w-full text-sm"><thead><tr class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"><th class="px-4 py-3">ID</th><th class="px-4 py-3">Vehicle ID</th><th class="px-4 py-3">Site</th><th class="px-4 py-3">Spot</th><th class="px-4 py-3">Start</th><th class="px-4 py-3">End</th><th class="px-4 py-3">Duration</th><th class="px-4 py-3">Status</th><th class="px-4 py-3">Actions</th></tr></thead><tbody class="divide-y divide-slate-100">`);
		const each_array_1 = ensure_array_like(data.bookings);
		if (each_array_1.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index_1 = 0, $$length = each_array_1.length; $$index_1 < $$length; $$index_1++) {
				let b = each_array_1[$$index_1];
				$$renderer.push(`<tr class="hover:bg-slate-50 transition-colors"><td class="px-4 py-3 font-mono text-xs text-slate-500"${attr("title", b.ID)}>${escape_html(short(b.ID))}</td><td class="px-4 py-3 font-mono text-xs text-slate-500"${attr("title", b.VehicleID)}>${escape_html(short(b.VehicleID))}</td><td class="px-4 py-3 text-slate-700">${escape_html(siteName(data.sites, b.SiteID))}</td><td class="px-4 py-3 font-medium">${escape_html(b.SpotLabel || "—")}</td><td class="px-4 py-3 text-slate-600 whitespace-nowrap">${escape_html(fmtDate(b.StartAt))}</td><td class="px-4 py-3 text-slate-600 whitespace-nowrap">${escape_html(fmtDate(b.EndAt))}</td><td class="px-4 py-3 text-slate-500">${escape_html(duration(b.StartAt, b.EndAt))}</td><td class="px-4 py-3"><span${attr_class(`inline-flex px-2 py-0.5 rounded-full text-xs font-medium ${stringify(statusBadge(b.Status))}`)}>${escape_html(b.Status)}</span></td><td class="px-4 py-3">`);
				if (b.Status === "confirmed") {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<form method="POST" action="?/cancel"><input type="hidden" name="id"${attr("value", b.ID)}/> <button type="submit" class="text-xs rounded-lg border border-red-300 text-red-600 px-2.5 py-1 hover:bg-red-50 transition-colors">Cancel</button></form>`);
				} else {
					$$renderer.push("<!--[-1-->");
					$$renderer.push(`<span class="text-slate-300 text-xs">—</span>`);
				}
				$$renderer.push(`<!--]--></td></tr>`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<tr><td colspan="9" class="px-4 py-12 text-center text-slate-400"><i class="ri-calendar-check-line text-2xl block mb-2"></i> No bookings match the current filters</td></tr>`);
		}
		$$renderer.push(`<!--]--></tbody></table></div> `);
		if (data.bookings.length === 50) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="px-4 py-3 border-t bg-slate-50 text-xs text-slate-500">Showing first 50 results. Refine filters to narrow results.</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--></div></div>`);
	});
}
//#endregion
export { _page as default };
