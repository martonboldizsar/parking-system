import { L as attr, a as head, i as ensure_array_like, r as derived, z as escape_html } from "../../../../chunks/dev.js";
import { n as fmtDate, r as short } from "../../../../chunks/utils2.js";
//#region src/routes/(app)/audit/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { data } = $$props;
		let q = "";
		let entity = "";
		let event = "";
		let expandedRow = null;
		const total = derived(() => data.audit.length);
		head("j3rly1", $$renderer, ($$renderer) => {
			$$renderer.title(($$renderer) => {
				$$renderer.push(`<title>Audit Log — ParkingOS</title>`);
			});
		});
		$$renderer.push(`<div class="p-6 md:p-8 space-y-5"><div><h1 class="text-xl font-semibold text-slate-900">Audit Log</h1> <p class="text-sm text-slate-500 mt-0.5">${escape_html(total())} event${escape_html(total() !== 1 ? "s" : "")} (most recent 100)</p></div> <form method="GET" class="bg-white rounded-xl border shadow-sm p-4"><div class="grid grid-cols-2 md:grid-cols-4 gap-3 items-end"><div class="col-span-2 md:col-span-1"><label for="audit-search" class="block text-xs font-medium text-slate-600 mb-1">Search</label> <input id="audit-search" type="text" name="q"${attr("value", q)} placeholder="Type, source…" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"/></div> <div><label for="audit-entity" class="block text-xs font-medium text-slate-600 mb-1">Entity type</label> `);
		$$renderer.select({
			id: "audit-entity",
			name: "entity",
			value: entity,
			class: "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
		}, ($$renderer) => {
			$$renderer.option({ value: "" }, ($$renderer) => {
				$$renderer.push(`All entities`);
			});
			$$renderer.push(`<!--[-->`);
			const each_array = ensure_array_like(data.entityTypes);
			for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
				let et = each_array[$$index];
				$$renderer.option({ value: et }, ($$renderer) => {
					$$renderer.push(`${escape_html(et)}`);
				});
			}
			$$renderer.push(`<!--]-->`);
		});
		$$renderer.push(`</div> <div><label for="audit-event" class="block text-xs font-medium text-slate-600 mb-1">Event type</label> `);
		$$renderer.select({
			id: "audit-event",
			name: "event",
			value: event,
			class: "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
		}, ($$renderer) => {
			$$renderer.option({ value: "" }, ($$renderer) => {
				$$renderer.push(`All events`);
			});
			$$renderer.push(`<!--[-->`);
			const each_array_1 = ensure_array_like(data.eventTypes);
			for (let $$index_1 = 0, $$length = each_array_1.length; $$index_1 < $$length; $$index_1++) {
				let ev = each_array_1[$$index_1];
				$$renderer.option({ value: ev }, ($$renderer) => {
					$$renderer.push(`${escape_html(ev)}`);
				});
			}
			$$renderer.push(`<!--]-->`);
		});
		$$renderer.push(`</div> <div class="flex gap-2"><button type="submit" class="flex-1 rounded-lg bg-slate-900 px-3 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"><i class="ri-filter-line mr-1"></i>Filter</button> <a href="/audit" class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors" title="Clear"><i class="ri-close-line"></i></a></div></div></form> <div class="bg-white rounded-xl border shadow-sm overflow-hidden"><div class="overflow-x-auto"><table class="w-full text-sm"><thead><tr class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"><th class="px-4 py-3">Time</th><th class="px-4 py-3">Entity</th><th class="px-4 py-3">Entity ID</th><th class="px-4 py-3">Event</th><th class="px-4 py-3">Actor</th><th class="px-4 py-3">Source</th><th class="px-4 py-3">Payload</th></tr></thead><tbody class="divide-y divide-slate-100">`);
		const each_array_2 = ensure_array_like(data.audit);
		if (each_array_2.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index_2 = 0, $$length = each_array_2.length; $$index_2 < $$length; $$index_2++) {
				let ev = each_array_2[$$index_2];
				$$renderer.push(`<tr class="hover:bg-slate-50 transition-colors"><td class="px-4 py-3 text-slate-500 whitespace-nowrap text-xs">${escape_html(fmtDate(ev.OccurredAt))}</td><td class="px-4 py-3"><span class="inline-flex px-2 py-0.5 rounded text-xs bg-blue-50 text-blue-700 font-medium">${escape_html(ev.EntityType)}</span></td><td class="px-4 py-3 font-mono text-xs text-slate-500"${attr("title", ev.EntityID)}>${escape_html(short(ev.EntityID))}</td><td class="px-4 py-3 text-slate-700 font-medium">${escape_html(ev.EventType)}</td><td class="px-4 py-3 font-mono text-xs text-slate-500"${attr("title", ev.ActorID ?? "")}>`);
				if (ev.ActorID) {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`${escape_html(short(ev.ActorID))}`);
				} else {
					$$renderer.push("<!--[-1-->");
					$$renderer.push(`<span class="text-slate-300">system</span>`);
				}
				$$renderer.push(`<!--]--></td><td class="px-4 py-3 text-xs text-slate-500">${escape_html(ev.SourceSystem || "—")}</td><td class="px-4 py-3">`);
				if (ev.Payload && Object.keys(ev.Payload).length > 0) {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<button class="text-xs text-cyan-600 hover:underline">${escape_html(expandedRow === ev.ID ? "Hide" : "View")}</button>`);
				} else {
					$$renderer.push("<!--[-1-->");
					$$renderer.push(`<span class="text-slate-300 text-xs">—</span>`);
				}
				$$renderer.push(`<!--]--></td></tr> `);
				if (expandedRow === ev.ID) {
					$$renderer.push("<!--[0-->");
					$$renderer.push(`<tr class="bg-slate-50"><td colspan="7" class="px-6 py-3"><pre class="text-xs text-slate-700 bg-slate-100 rounded-lg p-3 overflow-x-auto whitespace-pre-wrap">${escape_html(JSON.stringify(ev.Payload, null, 2))}</pre></td></tr>`);
				} else $$renderer.push("<!--[-1-->");
				$$renderer.push(`<!--]-->`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<tr><td colspan="7" class="px-4 py-12 text-center text-slate-400"><i class="ri-history-line text-2xl block mb-2"></i> No audit events found</td></tr>`);
		}
		$$renderer.push(`<!--]--></tbody></table></div> `);
		if (data.audit.length === 100) {
			$$renderer.push("<!--[0-->");
			$$renderer.push(`<div class="px-4 py-3 border-t bg-slate-50 text-xs text-slate-500">Showing most recent 100 events. Use filters to narrow results.</div>`);
		} else $$renderer.push("<!--[-1-->");
		$$renderer.push(`<!--]--></div></div>`);
	});
}
//#endregion
export { _page as default };
