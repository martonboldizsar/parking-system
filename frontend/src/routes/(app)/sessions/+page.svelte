<script lang="ts">
    import {
        buildCsvFilename,
        downloadCsv,
        fmtDate,
        short,
        statusBadge,
        duration,
        siteName,
        vehicleDisplay,
    } from "$lib/utils";

    let { data, form } = $props();
    const isAdmin = $derived((data as any).role === "admin");

    // local filter state mirrors URL params (forms are GET, so they update URL)
    let status = $state("");
    let siteId = $state("");
    let from = $state("");
    let to = $state("");

    $effect(() => {
        status = data.filters.status ?? "";
        siteId = data.filters.site_id ?? "";
        from = data.filters.from ?? "";
        to = data.filters.to ?? "";
    });

    const total = $derived(data.sessions.length);
    const active = $derived(
        data.sessions.filter((s: any) => s.Status === "active").length,
    );

    function exportSessionsCsv() {
        const rows = (data.sessions as any[]).map((s) => {
            const base = [
                s.LicensePlate,
                siteName(data.sites, s.SiteID),
                s.EntryAt,
                s.ExitAt ?? "",
                s.Source,
                s.Status,
            ];
            if (isAdmin) {
                base.unshift(s.ID, s.VehicleID);
            }
            return base;
        });
        const filename = buildCsvFilename("sessions", {
            site: siteName(data.sites, siteId),
            status,
            from,
            to,
        });
        const headers = [
            "license_plate",
            "site",
            "entry_at",
            "exit_at",
            "source",
            "status",
        ];
        if (isAdmin) {
            headers.unshift("session_id", "vehicle_id");
        }
        downloadCsv(filename, headers, rows);
    }
</script>

<svelte:head><title>Sessions — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">Sessions</h1>
            <p class="text-sm text-slate-500 mt-0.5">
                {total} shown · {active} active
            </p>
        </div>
        <button
            type="button"
            onclick={exportSessionsCsv}
            disabled={!siteId || data.sessions.length === 0}
            class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
        >
            <i class="ri-file-download-line mr-1"></i>Export CSV
        </button>
    </div>

    {#if form?.error}
        <div
            class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"
        >
            <i class="ri-error-warning-line mr-1"></i>{form.error}
        </div>
    {/if}

    <!-- Filters (GET form → URL params) -->
    <form method="GET" class="bg-white rounded-xl border shadow-sm p-4">
        <div
            class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-5 gap-3 items-end"
        >
            <div>
                <label
                    for="sessions-status"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Status</label
                >
                <select
                    id="sessions-status"
                    name="status"
                    bind:value={status}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">All</option>
                    <option value="active">Active</option>
                    <option value="completed">Completed</option>
                </select>
            </div>

            <div>
                <label
                    for="sessions-site"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Site</label
                >
                <select
                    id="sessions-site"
                    name="site_id"
                    bind:value={siteId}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">Choose site</option>
                    {#each data.sites as site}
                        <option value={site.ID}>{site.Name}</option>
                    {/each}
                </select>
            </div>

            <div>
                <label
                    for="sessions-from"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Entry from</label
                >
                <input
                    id="sessions-from"
                    type="date"
                    name="from"
                    bind:value={from}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="sessions-to"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Entry to</label
                >
                <input
                    id="sessions-to"
                    type="date"
                    name="to"
                    bind:value={to}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div class="flex gap-2">
                <button
                    type="submit"
                    class="flex-1 rounded-lg bg-slate-900 px-3 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"
                >
                    <i class="ri-filter-line mr-1"></i>Filter
                </button>
                <a
                    href="/sessions"
                    class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors"
                    title="Clear filters"
                >
                    <i class="ri-close-line"></i>
                </a>
            </div>
        </div>
    </form>

    {#if siteId}
        <!-- Table -->
        <div class="bg-white rounded-xl border shadow-sm overflow-hidden">
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead>
                        <tr
                            class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"
                        >
                            {#if isAdmin}
                                <th class="px-4 py-3">Session ID</th>
                            {/if}
                            <th class="px-4 py-3">Vehicle</th>
                            <th class="px-4 py-3">Site</th>
                            <th class="px-4 py-3">Entry</th>
                            <th class="px-4 py-3">Exit</th>
                            <th class="px-4 py-3">Duration</th>
                            <th class="px-4 py-3">Source</th>
                            <th class="px-4 py-3">Status</th>
                            <th class="px-4 py-3">Actions</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-100">
                        {#each data.sessions as s}
                            <tr class="hover:bg-slate-50 transition-colors">
                                {#if isAdmin}
                                    <td
                                        class="px-4 py-3 font-mono text-xs text-slate-500"
                                        title={(s as any).ID}
                                        >{short((s as any).ID)}</td
                                    >
                                {/if}
                                <td
                                    class="px-4 py-3 font-mono text-xs text-slate-500"
                                    title={vehicleDisplay(
                                        data.role ?? "",
                                        (s as any).VehicleID,
                                        (s as any).LicensePlate,
                                    ).title}
                                >
                                    <div>
                                        {vehicleDisplay(
                                            data.role ?? "",
                                            (s as any).VehicleID,
                                            (s as any).LicensePlate,
                                        ).primary}
                                    </div>
                                    {#if vehicleDisplay(data.role ?? "", (s as any).VehicleID, (s as any).LicensePlate).secondary}
                                        <div
                                            class="text-[11px] text-slate-600 font-semibold"
                                        >
                                            {vehicleDisplay(
                                                data.role ?? "",
                                                (s as any).VehicleID,
                                                (s as any).LicensePlate,
                                            ).secondary}
                                        </div>
                                    {/if}
                                </td>
                                <td class="px-4 py-3 text-slate-700"
                                    >{siteName(
                                        data.sites,
                                        (s as any).SiteID,
                                    )}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-600 whitespace-nowrap"
                                    >{fmtDate((s as any).EntryAt)}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-600 whitespace-nowrap"
                                    >{fmtDate((s as any).ExitAt)}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-500 whitespace-nowrap"
                                    >{duration(
                                        (s as any).EntryAt,
                                        (s as any).ExitAt,
                                    )}</td
                                >
                                <td class="px-4 py-3">
                                    <span
                                        class="inline-flex px-2 py-0.5 rounded text-xs font-medium {statusBadge(
                                            (s as any).Source,
                                        )}"
                                    >
                                        {(s as any).Source}
                                    </span>
                                </td>
                                <td class="px-4 py-3">
                                    <span
                                        class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                            (s as any).Status,
                                        )}"
                                    >
                                        {(s as any).Status}
                                    </span>
                                </td>
                                <td class="px-4 py-3">
                                    {#if (s as any).Status === "active"}
                                        <form
                                            method="POST"
                                            action="?/endSession"
                                        >
                                            <input
                                                type="hidden"
                                                name="id"
                                                value={(s as any).ID}
                                            />
                                            <button
                                                type="submit"
                                                class="text-xs rounded-lg border border-red-300 text-red-600 px-2.5 py-1 hover:bg-red-50 transition-colors"
                                            >
                                                End
                                            </button>
                                        </form>
                                    {:else}
                                        <span class="text-slate-300 text-xs"
                                            >—</span
                                        >
                                    {/if}
                                </td>
                            </tr>
                        {:else}
                            <tr>
                                <td
                                    colspan={isAdmin ? 9 : 8}
                                    class="px-4 py-12 text-center text-slate-400"
                                >
                                    <i class="ri-car-line text-2xl block mb-2"
                                    ></i>
                                    No sessions match the current filters
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            {#if data.sessions.length === 50}
                <div
                    class="px-4 py-3 border-t bg-slate-50 text-xs text-slate-500"
                >
                    Showing first 50 results. Refine filters to narrow results.
                </div>
            {/if}
        </div>
    {:else}
        <div
            class="bg-white rounded-xl border shadow-sm p-12 text-center text-slate-400"
        >
            <i class="ri-map-pin-line text-3xl block mb-3"></i>
            Choose a site to view sessions
        </div>
    {/if}
</div>
