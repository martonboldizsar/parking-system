import { L as attr, R as clsx, a as head, i as ensure_array_like, n as attr_class, r as derived, s as stringify, z as escape_html } from "../../../../chunks/dev.js";
import { a as statusBadge, i as siteName, n as fmtDate, r as short } from "../../../../chunks/utils2.js";
//#region src/routes/(app)/invitations/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { data, form } = $$props;
		let q = "";
		let status = "";
		let siteId = "";
		(/* @__PURE__ */ new Date()).toISOString().slice(0, 16);
		new Date(Date.now() + 864e5).toISOString().slice(0, 16);
		const total = derived(() => data.invitations.length);
		head("1ix7vhy", $$renderer, ($$renderer) => {
			$$renderer.title(($$renderer) => {
				$$renderer.push(`<title>Invitations — ParkingOS</title>`);
			});
		});
		$$renderer.push(`<div class="p-6 md:p-8 space-y-5"><div class="flex items-center justify-between"><div><h1 class="text-xl font-semibold text-slate-900">Invitations</h1> <p class="text-sm text-slate-500 mt-0.5">${escape_html(total())} result${escape_html(total() !== 1 ? "s" : "")}</p></div> <button class="flex items-center gap-2 rounded-lg bg-cyan-600 px-4 py-2 text-sm font-medium text-white hover:bg-cyan-700 transition-colors"><i${attr_class(clsx("ri-add-line"))}></i> ${escape_html("New Invitation")}</button></div> `);
		if (form?.error) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"><i class="ri-error-warning-line mr-1"></i>${escape_html(form.error)}</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> `);
		if (form?.ok && form?.token) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"><i class="ri-checkbox-circle-line mr-1"></i> Invitation created. Accept token: <code class="ml-1 font-mono bg-green-100 px-1 rounded">${escape_html(form.token)}</code></div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> `);
		$$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> <form method="GET" class="bg-white rounded-xl border shadow-sm p-4"><div class="grid grid-cols-2 md:grid-cols-4 gap-3 items-end"><div class="col-span-2 md:col-span-1"><label for="inv-search" class="block text-xs font-medium text-slate-600 mb-1">Search plate / name / email</label> <input id="inv-search" type="text" name="q"${attr("value", q)} placeholder="Search…" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <div><label for="inv-status" class="block text-xs font-medium text-slate-600 mb-1">Status</label> `);
		$$renderer.select({
			id: "inv-status",
			name: "status",
			value: status,
			class: "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
		}, ($$renderer) => {
			$$renderer.option({ value: "" }, ($$renderer) => {
				$$renderer.push(`All`);
			});
			$$renderer.option({ value: "pending" }, ($$renderer) => {
				$$renderer.push(`Pending`);
			});
			$$renderer.option({ value: "accepted" }, ($$renderer) => {
				$$renderer.push(`Accepted`);
			});
			$$renderer.option({ value: "expired" }, ($$renderer) => {
				$$renderer.push(`Expired`);
			});
			$$renderer.option({ value: "revoked" }, ($$renderer) => {
				$$renderer.push(`Revoked`);
			});
		});
		$$renderer.push(`</div> <div><label for="inv-site-filter" class="block text-xs font-medium text-slate-600 mb-1">Site</label> `);
		$$renderer.select({
			id: "inv-site-filter",
			name: "site_id",
			value: siteId,
			class: "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
		}, ($$renderer) => {
			$$renderer.option({ value: "" }, ($$renderer) => {
				$$renderer.push(`All sites`);
			});
			$$renderer.push(`<!--[-->`);
			const each_array_1 = ensure_array_like(data.sites);
			for (let $$index_1 = 0, $$length = each_array_1.length; $$index_1 < $$length; $$index_1++) {
				let site = each_array_1[$$index_1];
				$$renderer.option({ value: site.ID }, ($$renderer) => {
					$$renderer.push(`${escape_html(site.Name)}`);
				});
			}
			$$renderer.push(`<!--]-->`);
		});
		$$renderer.push(`</div> <div class="flex gap-2"><button type="submit" class="flex-1 rounded-lg bg-slate-900 px-3 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"><i class="ri-filter-line mr-1"></i>Filter</button> <a href="/invitations" class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors" title="Clear"><i class="ri-close-line"></i></a></div></div></form> <div class="bg-white rounded-xl border shadow-sm overflow-hidden"><div class="overflow-x-auto"><table class="w-full text-sm"><thead><tr class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"><th class="px-4 py-3">Plate</th><th class="px-4 py-3">Visitor</th><th class="px-4 py-3">Site</th><th class="px-4 py-3">Valid From</th><th class="px-4 py-3">Valid Until</th><th class="px-4 py-3">Status</th><th class="px-4 py-3">Token</th><th class="px-4 py-3">Actions</th></tr></thead><tbody class="divide-y divide-slate-100">`);
		const each_array_2 = ensure_array_like(data.invitations);
		if (each_array_2.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index_2 = 0, $$length = each_array_2.length; $$index_2 < $$length; $$index_2++) {
				let inv = each_array_2[$$index_2];
				$$renderer.push(`<tr class="hover:bg-slate-50 transition-colors"><td class="px-4 py-3 font-mono font-semibold text-sm">${escape_html(inv.LicensePlate)}</td><td class="px-4 py-3 text-slate-600">${escape_html(inv.VisitorName || "—")} `);
				if (inv.VisitorEmail) {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<div class="text-xs text-slate-400">${escape_html(inv.VisitorEmail)}</div>`);
				} else $$renderer.push("<!--[-1-->");
				$$renderer.push(`<!--]--></td><td class="px-4 py-3 text-slate-700">${escape_html(siteName(data.sites, inv.SiteID))}</td><td class="px-4 py-3 text-slate-600 whitespace-nowrap">${escape_html(fmtDate(inv.ValidFrom))}</td><td class="px-4 py-3 text-slate-600 whitespace-nowrap">${escape_html(fmtDate(inv.ValidUntil))}</td><td class="px-4 py-3"><span${attr_class(`inline-flex px-2 py-0.5 rounded-full text-xs font-medium ${stringify(statusBadge(inv.Status))}`)}>${escape_html(inv.Status)}</span></td><td class="px-4 py-3">`);
				if (inv.Token) {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<span class="font-mono text-xs text-slate-500"${attr("title", inv.Token)}>${escape_html(short(inv.Token))}</span>`);
				} else {
					$$renderer.push("<!--[-1-->");
					$$renderer.push(`<span class="text-slate-300">—</span>`);
				}
				$$renderer.push(`<!--]--></td><td class="px-4 py-3">`);
				if (inv.Status === "pending") {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<form method="POST" action="?/revoke"><input type="hidden" name="id"${attr("value", inv.ID)}/> <button type="submit" class="text-xs rounded-lg border border-red-300 text-red-600 px-2.5 py-1 hover:bg-red-50 transition-colors">Revoke</button></form>`);
				} else {
					$$renderer.push("<!--[-1-->");
					$$renderer.push(`<span class="text-slate-300 text-xs">—</span>`);
				}
				$$renderer.push(`<!--]--></td></tr>`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<tr><td colspan="8" class="px-4 py-12 text-center text-slate-400"><i class="ri-mail-send-line text-2xl block mb-2"></i> No invitations match the current filters</td></tr>`);
		}
		$$renderer.push(`<!--]--></tbody></table></div> `);
		if (data.invitations.length === 50) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="px-4 py-3 border-t bg-slate-50 text-xs text-slate-500">Showing first 50 results. Refine filters to narrow results.</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--></div></div>`);
	});
}
//#endregion
export { _page as default };
