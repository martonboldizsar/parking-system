<script lang="ts">
    import {
        fmtDate,
        short,
        statusBadge,
        duration,
        siteName,
    } from "$lib/utils";

    let { data, form } = $props();

    let createSiteId = $state("");
    let createPlate = $state("");
    let createSpotLabel = $state("");
    let createStartAt = $state("");
    let createEndAt = $state("");

    let q = $state("");
    let status = $state("");
    let siteId = $state("");
    let from = $state("");
    let to = $state("");

    $effect(() => {
        q = data.filters.q ?? "";
        status = data.filters.status ?? "";
        siteId = data.filters.site_id ?? "";
        from = data.filters.from ?? "";
        to = data.filters.to ?? "";

        createSiteId = data.selectedSiteId ?? data.sites[0]?.ID ?? "";

        if (!createStartAt) {
            const now = new Date();
            const inOneHour = new Date(now.getTime() + 60 * 60 * 1000);
            createStartAt = now.toISOString().slice(0, 16);
            createEndAt = inOneHour.toISOString().slice(0, 16);
        }

        if (form?.ok && form?.action === "create") {
            createPlate = "";
            createSpotLabel = "";
        }
    });

    const total = $derived(data.bookings.length);

    const metrics = $derived((data.slotMetrics ?? {}) as any);
    const metricsBookings = $derived((metrics.Bookings ?? []) as any[]);
    const activeSessions = $derived((metrics.ActiveSessions ?? []) as any[]);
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
    </div>

    {#if form?.error}
        <div
            class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"
        >
            <i class="ri-error-warning-line mr-1"></i>{form.error}
        </div>
    {/if}

    {#if form?.ok && form?.action === "create"}
        <div
            class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"
        >
            <i class="ri-checkbox-circle-line mr-1"></i>Booking created.
        </div>
    {/if}

    <div class="grid lg:grid-cols-3 gap-5">
        <div class="lg:col-span-2 bg-white rounded-xl border shadow-sm p-4">
            <h2 class="font-semibold text-slate-800 mb-3">Create Booking</h2>
            <form
                method="POST"
                action="?/create"
                class="grid md:grid-cols-5 gap-3 items-end"
            >
                <div>
                    <label
                        for="create-site"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Site</label
                    >
                    <select
                        id="create-site"
                        name="site_id"
                        bind:value={createSiteId}
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                        required
                    >
                        <option value="" disabled>Select site</option>
                        {#each data.sites as site}
                            <option value={site.ID}>{site.Name}</option>
                        {/each}
                    </select>
                </div>

                <div>
                    <label
                        for="create-plate"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >License plate</label
                    >
                    <input
                        id="create-plate"
                        type="text"
                        name="license_plate"
                        bind:value={createPlate}
                        placeholder="ABC-123"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm uppercase focus:outline-none focus:ring-2 focus:ring-cyan-500"
                        required
                    />
                </div>

                <div>
                    <label
                        for="create-spot"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Spot label</label
                    >
                    <input
                        id="create-spot"
                        type="text"
                        name="spot_label"
                        bind:value={createSpotLabel}
                        placeholder="A-12"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>

                <div>
                    <label
                        for="create-start"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Start</label
                    >
                    <input
                        id="create-start"
                        type="datetime-local"
                        name="start_at"
                        bind:value={createStartAt}
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                        required
                    />
                </div>

                <div>
                    <label
                        for="create-end"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >End</label
                    >
                    <input
                        id="create-end"
                        type="datetime-local"
                        name="end_at"
                        bind:value={createEndAt}
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                        required
                    />
                </div>

                <div class="md:col-span-5">
                    <button
                        type="submit"
                        class="rounded-lg bg-slate-900 px-4 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"
                    >
                        <i class="ri-calendar-check-line mr-1"></i>Create
                        booking
                    </button>
                </div>
            </form>
        </div>

        <div class="bg-white rounded-xl border shadow-sm p-4 space-y-3">
            <h2 class="font-semibold text-slate-800">Slot Status</h2>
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
                                        short((b as any).UserID)}
                                </div>
                            </li>
                        {:else}
                            <li class="text-xs text-slate-400">
                                No bookings in selected window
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
                    placeholder="A-42 or vehicle ID…"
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
                    <option value="">All sites</option>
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

    <!-- Table -->
    <div class="bg-white rounded-xl border shadow-sm overflow-hidden">
        <div class="overflow-x-auto">
            <table class="w-full text-sm">
                <thead>
                    <tr
                        class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"
                    >
                        <th class="px-4 py-3">ID</th>
                        <th class="px-4 py-3">Vehicle ID</th>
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
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-500"
                                title={(b as any).ID}>{short((b as any).ID)}</td
                            >
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-500"
                                title={(b as any).VehicleID}
                                >{short((b as any).VehicleID)}</td
                            >
                            <td class="px-4 py-3 text-slate-700"
                                >{siteName(data.sites, (b as any).SiteID)}</td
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
                            <td class="px-4 py-3">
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
                                {:else}
                                    <span class="text-slate-300 text-xs">—</span
                                    >
                                {/if}
                            </td>
                        </tr>
                    {:else}
                        <tr>
                            <td
                                colspan="9"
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
            <div class="px-4 py-3 border-t bg-slate-50 text-xs text-slate-500">
                Showing first 50 results. Refine filters to narrow results.
            </div>
        {/if}
    </div>
</div>
