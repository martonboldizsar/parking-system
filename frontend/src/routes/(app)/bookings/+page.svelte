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
    const canUpdatePlates = $derived(
        (data as any).role === "admin" ||
            (data as any).role === "site_manager" ||
            (data as any).role === "user",
    );

    let q = $state("");
    let status = $state("");
    let siteId = $state("");
    let metricsSiteId = $state("");
    let from = $state("");
    let to = $state("");

    $effect(() => {
        q = data.filters.q ?? "";
        status = data.filters.status ?? "";
        siteId = data.filters.site_id ?? "";
        metricsSiteId =
            data.filters.metrics_site_id ?? data.selectedSiteId ?? "";
        from = data.filters.from ?? "";
        to = data.filters.to ?? "";
    });

    const total = $derived(data.bookings.length);

    const metrics = $derived((data.slotMetrics ?? {}) as any);
    const metricsBookings = $derived((metrics.Bookings ?? []) as any[]);
    const activeSessions = $derived((metrics.ActiveSessions ?? []) as any[]);
    const selectedMetricsSiteName = $derived(
        siteName(data.sites, data.selectedSiteId),
    );
    const chosenSpotStates = $derived.by(() => {
        const grouped = new Map<string, { label: string; count: number }>();
        for (const b of metricsBookings) {
            const label = String((b as any).SpotLabel ?? "").trim();
            if (!label) continue;
            const current = grouped.get(label);
            if (current) {
                current.count += 1;
            } else {
                grouped.set(label, { label, count: 1 });
            }
        }
        return Array.from(grouped.values()).sort((a, b) =>
            a.label.localeCompare(b.label),
        );
    });

    function refreshSlotStatus(event: Event) {
        const select = event.currentTarget as HTMLSelectElement | null;
        select?.form?.requestSubmit();
    }

    function exportBookingsCsv() {
        const rows = (data.bookings as any[]).map((b) => {
            const base = [
                b.LicensePlate,
                siteName(data.sites, b.SiteID),
                b.SpotLabel ?? "",
                b.StartAt,
                b.EndAt,
                b.Status,
            ];
            if (isAdmin) {
                base.unshift(b.ID, b.VehicleID);
            }
            return base;
        });
        const filename = buildCsvFilename("bookings", {
            site: siteName(data.sites, siteId),
            q,
            status,
            from,
            to,
        });
        const headers = [
            "license_plate",
            "site",
            "spot_label",
            "start_at",
            "end_at",
            "status",
        ];
        if (isAdmin) {
            headers.unshift("booking_id", "vehicle_id");
        }
        downloadCsv(filename, headers, rows);
    }
</script>

<svelte:head><title>Bookings — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">Bookings</h1>
            <p class="text-sm text-slate-500 mt-0.5">
                {total} result{total !== 1 ? "s" : ""}
            </p>
        </div>
        <button
            type="button"
            onclick={exportBookingsCsv}
            disabled={!siteId || data.bookings.length === 0}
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
    {#if form?.ok && form?.action === "updatePlate"}
        <div
            class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"
        >
            <i class="ri-checkbox-circle-line mr-1"></i>License plate updated.
        </div>
    {/if}

    <div class="grid lg:grid-cols-3 gap-5">
        <div class="bg-white rounded-xl border shadow-sm p-4 space-y-3">
            <div class="flex items-center justify-between gap-2">
                <h2 class="font-semibold text-slate-800">Slot Status</h2>
                <span class="text-xs text-slate-500"
                    >{selectedMetricsSiteName}</span
                >
            </div>

            <form method="GET" class="grid grid-cols-1 gap-2">
                <input type="hidden" name="q" value={q} />
                <input type="hidden" name="status" value={status} />
                <input type="hidden" name="site_id" value={siteId} />
                <input type="hidden" name="from" value={from} />
                <input type="hidden" name="to" value={to} />
                <select
                    id="metrics-site"
                    name="metrics_site_id"
                    bind:value={metricsSiteId}
                    onchange={refreshSlotStatus}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">Choose site</option>
                    {#each data.sites as site}
                        <option value={site.ID}>{site.Name}</option>
                    {/each}
                </select>
            </form>

            {#if data.slotMetrics}
                <div class="grid grid-cols-2 gap-2">
                    <div class="rounded-lg bg-slate-50 px-3 py-2">
                        <div class="text-xs text-slate-500">Total slots</div>
                        <div class="text-xl font-semibold text-slate-900">
                            {metrics.TotalSlots}
                        </div>
                    </div>
                    <div class="rounded-lg bg-green-50 px-3 py-2">
                        <div class="text-xs text-green-700">Occupied now</div>
                        <div class="text-xl font-semibold text-green-800">
                            {metrics.OccupiedNow}
                        </div>
                    </div>
                    <div class="rounded-lg bg-blue-50 px-3 py-2">
                        <div class="text-xs text-blue-700">
                            Booked in window
                        </div>
                        <div class="text-xl font-semibold text-blue-800">
                            {metrics.BookedInWindow}
                        </div>
                    </div>
                    <div class="rounded-lg bg-amber-50 px-3 py-2">
                        <div class="text-xs text-amber-700">Available now</div>
                        <div class="text-xl font-semibold text-amber-800">
                            {metrics.AvailableNow}
                        </div>
                    </div>
                </div>

                <div
                    class="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2"
                >
                    <div
                        class="text-xs text-emerald-700 uppercase tracking-wide"
                    >
                        Free / all
                    </div>
                    <div class="text-lg font-semibold text-emerald-800">
                        {metrics.AvailableNow ?? 0}/{metrics.TotalSlots ?? 0}
                    </div>
                </div>

                <div>
                    <h3
                        class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1"
                    >
                        Active occupancy
                    </h3>
                    <ul class="space-y-1.5 max-h-28 overflow-auto">
                        {#each activeSessions as s}
                            <li
                                class="text-xs rounded border border-slate-200 px-2 py-1.5"
                            >
                                <span class="font-mono text-slate-700"
                                    >{(s as any).LicensePlate}</span
                                >
                                {#if isAdmin}
                                    <span class="text-slate-400">
                                        ({short((s as any).VehicleID)})
                                    </span>
                                {/if}
                                <span class="text-slate-500">
                                    · in since {fmtDate(
                                        (s as any).EntryAt,
                                    )}</span
                                >
                            </li>
                        {:else}
                            <li class="text-xs text-slate-400">
                                No active sessions
                            </li>
                        {/each}
                    </ul>
                </div>

                <div>
                    <h3
                        class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1"
                    >
                        Upcoming / current bookings
                    </h3>
                    <ul class="space-y-1.5 max-h-40 overflow-auto">
                        {#each metricsBookings as b}
                            <li
                                class="text-xs rounded border border-slate-200 px-2 py-1.5"
                            >
                                <div class="font-mono text-slate-700">
                                    {(b as any).LicensePlate}
                                    {#if isAdmin}
                                        <span class="text-slate-400">
                                            ({short((b as any).VehicleID)})
                                        </span>
                                    {/if}
                                    {(b as any).SpotLabel
                                        ? `(${(b as any).SpotLabel})`
                                        : ""}
                                </div>
                                <div class="text-slate-500">
                                    {fmtDate((b as any).StartAt)} → {fmtDate(
                                        (b as any).EndAt,
                                    )}
                                </div>
                                <div class="text-slate-400">
                                    for {(b as any).UserName ||
                                        (isAdmin
                                            ? short((b as any).UserID)
                                            : "assigned user")}
                                </div>
                            </li>
                        {:else}
                            <li class="text-xs text-slate-400">
                                No bookings in selected window
                            </li>
                        {/each}
                    </ul>
                </div>

                <div>
                    <h3
                        class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1"
                    >
                        Chosen spots state
                    </h3>
                    <ul class="space-y-1.5 max-h-28 overflow-auto">
                        {#each chosenSpotStates as s}
                            <li
                                class="text-xs rounded border border-slate-200 px-2 py-1.5 flex items-center justify-between"
                            >
                                <span class="font-mono text-slate-700"
                                    >{s.label}</span
                                >
                                <span class="text-slate-500">
                                    booked in window: {s.count}
                                </span>
                            </li>
                        {:else}
                            <li class="text-xs text-slate-400">
                                No chosen spot labels in selected window
                            </li>
                        {/each}
                    </ul>
                </div>
            {:else}
                <p class="text-sm text-slate-400">
                    Select a site to load slot metrics.
                </p>
            {/if}
        </div>
    </div>

    <!-- Filters -->
    <form method="GET" class="bg-white rounded-xl border shadow-sm p-4">
        <div
            class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-3 items-end"
        >
            <div class="col-span-2 md:col-span-1">
                <label
                    for="bookings-search"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Search spot / vehicle</label
                >
                <input
                    id="bookings-search"
                    type="text"
                    name="q"
                    bind:value={q}
                    placeholder="A-42 or plate…"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="bookings-status"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Status</label
                >
                <select
                    id="bookings-status"
                    name="status"
                    bind:value={status}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">All</option>
                    <option value="confirmed">Confirmed</option>
                    <option value="cancelled">Cancelled</option>
                    <option value="completed">Completed</option>
                    <option value="no_show">No show</option>
                </select>
            </div>

            <div>
                <label
                    for="bookings-site"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Site</label
                >
                <select
                    id="bookings-site"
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
                    for="bookings-from"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Start from</label
                >
                <input
                    id="bookings-from"
                    type="date"
                    name="from"
                    bind:value={from}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="bookings-to"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Start to</label
                >
                <input
                    id="bookings-to"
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
                    href="/bookings"
                    class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors"
                    title="Clear"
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
                                <th class="px-4 py-3">ID</th>
                            {/if}
                            <th class="px-4 py-3">Vehicle</th>
                            <th class="px-4 py-3">Site</th>
                            <th class="px-4 py-3">Spot</th>
                            <th class="px-4 py-3">Start</th>
                            <th class="px-4 py-3">End</th>
                            <th class="px-4 py-3">Duration</th>
                            <th class="px-4 py-3">Status</th>
                            <th class="px-4 py-3">Actions</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-100">
                        {#each data.bookings as b}
                            <tr class="hover:bg-slate-50 transition-colors">
                                {#if isAdmin}
                                    <td
                                        class="px-4 py-3 font-mono text-xs text-slate-500"
                                        title={(b as any).ID}
                                        >{short((b as any).ID)}</td
                                    >
                                {/if}
                                <td
                                    class="px-4 py-3 font-mono text-xs text-slate-500"
                                    title={vehicleDisplay(
                                        data.role ?? "",
                                        (b as any).VehicleID,
                                        (b as any).LicensePlate,
                                    ).title}
                                >
                                    <div>
                                        {vehicleDisplay(
                                            data.role ?? "",
                                            (b as any).VehicleID,
                                            (b as any).LicensePlate,
                                        ).primary}
                                    </div>
                                    {#if vehicleDisplay(data.role ?? "", (b as any).VehicleID, (b as any).LicensePlate).secondary}
                                        <div
                                            class="text-[11px] text-slate-600 font-semibold"
                                        >
                                            {vehicleDisplay(
                                                data.role ?? "",
                                                (b as any).VehicleID,
                                                (b as any).LicensePlate,
                                            ).secondary}
                                        </div>
                                    {/if}
                                </td>
                                <td class="px-4 py-3 text-slate-700"
                                    >{siteName(
                                        data.sites,
                                        (b as any).SiteID,
                                    )}</td
                                >
                                <td class="px-4 py-3 font-medium"
                                    >{(b as any).SpotLabel || "—"}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-600 whitespace-nowrap"
                                    >{fmtDate((b as any).StartAt)}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-600 whitespace-nowrap"
                                    >{fmtDate((b as any).EndAt)}</td
                                >
                                <td class="px-4 py-3 text-slate-500"
                                    >{duration(
                                        (b as any).StartAt,
                                        (b as any).EndAt,
                                    )}</td
                                >
                                <td class="px-4 py-3">
                                    <span
                                        class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                            (b as any).Status,
                                        )}"
                                    >
                                        {(b as any).Status}
                                    </span>
                                </td>
                                <td class="px-4 py-3 space-y-2">
                                    {#if canUpdatePlates}
                                        <form
                                            method="POST"
                                            action="?/updatePlate"
                                            class="flex items-center gap-1"
                                        >
                                            <input
                                                type="hidden"
                                                name="vehicle_id"
                                                value={(b as any).VehicleID}
                                            />
                                            <input
                                                type="text"
                                                name="license_plate"
                                                value={(b as any).LicensePlate}
                                                class="w-28 rounded border border-slate-300 px-2 py-1 text-xs focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                                aria-label="New license plate"
                                            />
                                            <button
                                                type="submit"
                                                class="text-xs rounded-lg border border-cyan-300 text-cyan-700 px-2 py-1 hover:bg-cyan-50 transition-colors"
                                            >
                                                Update
                                            </button>
                                        </form>
                                    {/if}

                                    {#if (b as any).Status === "confirmed"}
                                        <form method="POST" action="?/cancel">
                                            <input
                                                type="hidden"
                                                name="id"
                                                value={(b as any).ID}
                                            />
                                            <button
                                                type="submit"
                                                class="text-xs rounded-lg border border-red-300 text-red-600 px-2.5 py-1 hover:bg-red-50 transition-colors"
                                            >
                                                Cancel
                                            </button>
                                        </form>
                                    {:else if !canUpdatePlates}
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
                                    <i
                                        class="ri-calendar-check-line text-2xl block mb-2"
                                    ></i>
                                    No bookings match the current filters
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            {#if data.bookings.length === 50}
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
            Choose a site to view bookings
        </div>
    {/if}
</div>
