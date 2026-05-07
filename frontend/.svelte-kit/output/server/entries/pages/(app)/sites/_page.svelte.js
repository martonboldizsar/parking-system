import { R as clsx, a as head, i as ensure_array_like, n as attr_class, r as derived, s as stringify, z as escape_html } from "../../../../chunks/dev.js";
import "../../../../chunks/state.js";
import { r as short } from "../../../../chunks/utils2.js";
//#region src/routes/(app)/sites/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { data, form } = $$props;
		let selectedSiteId = "";
		derived(() => data.gates[0] ? data.gates[0].UnifiDoorID : "");
		head("xytsfi", $$renderer, ($$renderer) => {
			$$renderer.title(($$renderer) => {
				$$renderer.push(`<title>Sites &amp; Gates — ParkingOS</title>`);
			});
		});
		$$renderer.push(`<div class="p-6 md:p-8 space-y-6"><div class="flex items-center justify-between"><h1 class="text-xl font-semibold text-slate-900">Sites &amp; Gates</h1> <button class="flex items-center gap-2 rounded-lg bg-cyan-600 px-4 py-2 text-sm font-medium text-white hover:bg-cyan-700 transition-colors"><i${attr_class(clsx("ri-add-line"))}></i> ${escape_html("New Site")}</button></div> `);
		if (form?.error) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"><i class="ri-error-warning-line mr-1"></i>${escape_html(form.error)}</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> `);
		if (form?.ok && form?.message) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"><i class="ri-checkbox-circle-line mr-1"></i>${escape_html(form.message)}</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> `);
		if (form?.ok && form?.action === "simulateLpr") {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-cyan-50 border border-cyan-200 px-4 py-3 text-sm text-cyan-800"><i class="ri-radar-line mr-1"></i>LPR event queued — check Sessions
            for the result.</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> `);
		if (form?.ok && (form?.action === "createSite" || form?.action === "createGate" || form?.action === "unlockGate")) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"><i class="ri-checkbox-circle-line mr-1"></i> ${escape_html(form.action === "createSite" ? "Site created." : form.action === "createGate" ? "Gate created." : "Gate unlock command sent.")}</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> `);
		$$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--> <div class="grid lg:grid-cols-3 gap-6"><div class="bg-white rounded-xl border shadow-sm"><div class="px-5 py-4 border-b"><h2 class="font-semibold text-slate-800">Sites (${escape_html(data.sites.length)})</h2></div> <ul class="divide-y">`);
		const each_array = ensure_array_like(data.sites);
		if (each_array.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
				let site = each_array[$$index];
				$$renderer.push(`<li><button${attr_class(`w-full text-left px-5 py-3.5 hover:bg-slate-50 transition-colors ${stringify(selectedSiteId === site.ID ? "bg-cyan-50 border-l-4 border-cyan-500" : "")}`)}><div class="font-medium text-sm text-slate-800">${escape_html(site.Name)}</div> `);
				if (site.Description) {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<div class="text-xs text-slate-500 mt-0.5">${escape_html(site.Description)}</div>`);
				} else $$renderer.push("<!--[-1-->");
				$$renderer.push(`<!--]--> <div class="text-xs text-slate-400 mt-0.5 font-mono">${escape_html(short(site.ID))}</div></button></li>`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<li class="px-5 py-8 text-center text-slate-400 text-sm"><i class="ri-map-pin-line text-2xl block mb-2"></i> No sites yet — create one above</li>`);
		}
		$$renderer.push(`<!--]--></ul></div> <div class="lg:col-span-2 space-y-4">`);
		$$renderer.push("<!--[-1-->");
		$$renderer.push(`<div class="bg-white rounded-xl border shadow-sm p-12 text-center text-slate-400"><i class="ri-map-pin-line text-3xl block mb-3"></i> Select a site to view its gates</div>`);
		$$renderer.push(`<!--]--></div></div></div>`);
	});
}
//#endregion
export { _page as default };
