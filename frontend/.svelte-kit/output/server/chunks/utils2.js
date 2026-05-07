//#region src/lib/utils.ts
function fmtDate(iso) {
	if (!iso) return "—";
	return new Date(iso).toLocaleString("en-GB", {
		day: "2-digit",
		month: "short",
		year: "numeric",
		hour: "2-digit",
		minute: "2-digit"
	});
}
function short(id) {
	if (!id) return "—";
	return id.slice(0, 8) + "…";
}
function duration(from, to) {
	if (!to) return "ongoing";
	const ms = new Date(to).getTime() - new Date(from).getTime();
	const h = Math.floor(ms / 36e5);
	const m = Math.floor(ms % 36e5 / 6e4);
	return h > 0 ? `${h}h ${m}m` : `${m}m`;
}
function statusBadge(status) {
	return {
		active: "bg-green-100 text-green-800",
		completed: "bg-slate-100 text-slate-600",
		confirmed: "bg-blue-100 text-blue-800",
		cancelled: "bg-red-100 text-red-700",
		no_show: "bg-orange-100 text-orange-700",
		pending: "bg-yellow-100 text-yellow-800",
		accepted: "bg-green-100 text-green-800",
		expired: "bg-slate-100 text-slate-500",
		revoked: "bg-red-100 text-red-700",
		online: "bg-green-100 text-green-800",
		offline: "bg-red-100 text-red-700",
		unknown: "bg-slate-100 text-slate-500",
		lpr: "bg-cyan-100 text-cyan-800",
		manual: "bg-purple-100 text-purple-800",
		booking: "bg-indigo-100 text-indigo-800"
	}[status] ?? "bg-slate-100 text-slate-700";
}
function siteName(sites, id) {
	if (!id) return "—";
	return sites.find((s) => s.ID === id)?.Name ?? short(id);
}
//#endregion
export { statusBadge as a, siteName as i, fmtDate as n, short as r, duration as t };
