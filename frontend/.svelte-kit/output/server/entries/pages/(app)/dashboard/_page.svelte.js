import { a as head, i as ensure_array_like, n as attr_class, r as derived, s as stringify, z as escape_html } from "../../../../chunks/dev.js";
import { a as statusBadge, i as siteName, n as fmtDate, r as short } from "../../../../chunks/utils2.js";
//#region src/routes/(app)/dashboard/+page.svelte
function _page($$renderer, $$props) {
	$$renderer.component(($$renderer) => {
		let { data } = $$props;
		const activeSessions = derived(() => data.sessions.filter((s) => s.Status === "active").length);
		derived(() => data.sessions.length);
		const pendingInvites = derived(() => data.invitations.filter((i) => i.Status === "pending").length);
		const confirmedBkg = derived(() => data.bookings.filter((b) => b.Status === "confirmed").length);
		const totalSites = derived(() => data.sites.length);
		const recentSessions = derived(() => [...data.sessions].slice(0, 8));
		const recentInvitations = derived(() => [...data.invitations].slice(0, 6));
		const recentAudit = derived(() => [...data.audit].slice(0, 8));
		const stats = derived(() => [
			{
				label: "Active Sessions",
				value: activeSessions(),
				icon: "ri-car-line",
				color: "bg-green-500"
			},
			{
				label: "Confirmed Bookings",
				value: confirmedBkg(),
				icon: "ri-calendar-check-line",
				color: "bg-blue-500"
			},
			{
				label: "Pending Invitations",
				value: pendingInvites(),
				icon: "ri-mail-send-line",
				color: "bg-yellow-500"
			},
			{
				label: "Sites",
				value: totalSites(),
				icon: "ri-map-pin-line",
				color: "bg-cyan-500"
			}
		]);
		head("1tyszyy", $$renderer, ($$renderer) => {
			$$renderer.title(($$renderer) => {
				$$renderer.push(`<title>Dashboard — ParkingOS</title>`);
			});
		});
		$$renderer.push(`<div class="p-6 md:p-8 space-y-6"><div class="flex items-center justify-between"><div><h1 class="text-xl font-semibold text-slate-900">Dashboard</h1> <p class="text-sm text-slate-500 mt-0.5">API: <span class="inline-flex items-center gap-1"><span${attr_class(`w-2 h-2 rounded-full ${stringify(data.health?.status === "ok" ? "bg-green-500" : "bg-red-500")}`)}></span> ${escape_html(data.health?.status ?? "unknown")}</span></p></div></div> <div class="grid grid-cols-2 lg:grid-cols-4 gap-4"><!--[-->`);
		const each_array = ensure_array_like(stats());
		for (let $$index = 0, $$length = each_array.length; $$index < $$length; $$index++) {
			let s = each_array[$$index];
			$$renderer.push(`<div class="bg-white rounded-xl border p-5 shadow-sm"><div class="flex items-center justify-between"><span class="text-sm text-slate-500">${escape_html(s.label)}</span> <span${attr_class(`w-9 h-9 rounded-lg ${stringify(s.color)} flex items-center justify-center`)}><i${attr_class(`${stringify(s.icon)} text-white text-lg`)}></i></span></div> <p class="mt-3 text-3xl font-bold text-slate-900">${escape_html(s.value)}</p></div>`);
		}
		$$renderer.push(`<!--]--></div> <div class="grid lg:grid-cols-2 gap-6"><div class="bg-white rounded-xl border shadow-sm"><div class="px-5 py-4 border-b flex items-center justify-between"><h2 class="font-semibold text-slate-800">Recent Sessions</h2> <a href="/sessions" class="text-xs text-cyan-600 hover:underline">View all →</a></div> <div class="overflow-x-auto"><table class="w-full text-sm"><thead><tr class="border-b bg-slate-50 text-left text-xs text-slate-500 uppercase tracking-wide"><th class="px-4 py-2">ID</th><th class="px-4 py-2">Site</th><th class="px-4 py-2">Entry</th><th class="px-4 py-2">Status</th></tr></thead><tbody>`);
		const each_array_1 = ensure_array_like(recentSessions());
		if (each_array_1.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index_1 = 0, $$length = each_array_1.length; $$index_1 < $$length; $$index_1++) {
				let s = each_array_1[$$index_1];
				$$renderer.push(`<tr class="border-b last:border-0 hover:bg-slate-50"><td class="px-4 py-2.5 font-mono text-xs text-slate-500">${escape_html(short(s.ID))}</td><td class="px-4 py-2.5 text-slate-700">${escape_html(siteName(data.sites, s.SiteID))}</td><td class="px-4 py-2.5 text-slate-600">${escape_html(fmtDate(s.EntryAt))}</td><td class="px-4 py-2.5"><span${attr_class(`inline-flex px-2 py-0.5 rounded-full text-xs font-medium ${stringify(statusBadge(s.Status))}`)}>${escape_html(s.Status)}</span></td></tr>`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<tr><td colspan="4" class="px-4 py-6 text-center text-slate-400 text-sm">No sessions yet</td></tr>`);
		}
		$$renderer.push(`<!--]--></tbody></table></div></div> <div class="bg-white rounded-xl border shadow-sm"><div class="px-5 py-4 border-b flex items-center justify-between"><h2 class="font-semibold text-slate-800">Recent Invitations</h2> <a href="/invitations" class="text-xs text-cyan-600 hover:underline">View all →</a></div> <div class="overflow-x-auto"><table class="w-full text-sm"><thead><tr class="border-b bg-slate-50 text-left text-xs text-slate-500 uppercase tracking-wide"><th class="px-4 py-2">Plate</th><th class="px-4 py-2">Site</th><th class="px-4 py-2">Valid Until</th><th class="px-4 py-2">Status</th></tr></thead><tbody>`);
		const each_array_2 = ensure_array_like(recentInvitations());
		if (each_array_2.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index_2 = 0, $$length = each_array_2.length; $$index_2 < $$length; $$index_2++) {
				let inv = each_array_2[$$index_2];
				$$renderer.push(`<tr class="border-b last:border-0 hover:bg-slate-50"><td class="px-4 py-2.5 font-mono text-xs">${escape_html(inv.LicensePlate)}</td><td class="px-4 py-2.5 text-slate-700">${escape_html(siteName(data.sites, inv.SiteID))}</td><td class="px-4 py-2.5 text-slate-600">${escape_html(fmtDate(inv.ValidUntil))}</td><td class="px-4 py-2.5"><span${attr_class(`inline-flex px-2 py-0.5 rounded-full text-xs font-medium ${stringify(statusBadge(inv.Status))}`)}>${escape_html(inv.Status)}</span></td></tr>`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<tr><td colspan="4" class="px-4 py-6 text-center text-slate-400 text-sm">No invitations yet</td></tr>`);
		}
		$$renderer.push(`<!--]--></tbody></table></div></div></div> <div class="bg-white rounded-xl border shadow-sm"><div class="px-5 py-4 border-b flex items-center justify-between"><h2 class="font-semibold text-slate-800">Recent Audit Events</h2> <a href="/audit" class="text-xs text-cyan-600 hover:underline">View all →</a></div> <div class="overflow-x-auto"><table class="w-full text-sm"><thead><tr class="border-b bg-slate-50 text-left text-xs text-slate-500 uppercase tracking-wide"><th class="px-4 py-2">Time</th><th class="px-4 py-2">Entity</th><th class="px-4 py-2">Event</th><th class="px-4 py-2">Source</th></tr></thead><tbody>`);
		const each_array_3 = ensure_array_like(recentAudit());
		if (each_array_3.length !== 0) {
			$$renderer.push("<!--[-->");
			for (let $$index_3 = 0, $$length = each_array_3.length; $$index_3 < $$length; $$index_3++) {
				let ev = each_array_3[$$index_3];
				$$renderer.push(`<tr class="border-b last:border-0 hover:bg-slate-50"><td class="px-4 py-2.5 text-slate-500 whitespace-nowrap">${escape_html(fmtDate(ev.OccurredAt))}</td><td class="px-4 py-2.5"><span class="inline-flex px-2 py-0.5 rounded text-xs bg-slate-100 text-slate-600">${escape_html(ev.EntityType)}</span></td><td class="px-4 py-2.5 text-slate-700">${escape_html(ev.EventType)}</td><td class="px-4 py-2.5 text-slate-500 text-xs">${escape_html(ev.SourceSystem ?? "—")}</td></tr>`);
			}
		} else {
			$$renderer.push("<!--[!-->");
			$$renderer.push(`<tr><td colspan="4" class="px-4 py-6 text-center text-slate-400 text-sm">No audit events yet</td></tr>`);
		}
		$$renderer.push(`<!--]--></tbody></table></div></div></div>`);
	});
}
//#endregion
export { _page as default };
