<script lang="ts">
    import {
        fmtDate,
        short,
        statusBadge,
        duration,
        siteName,
    } from "$lib/utils";

    let { data, form } = $props();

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
    });

    const total = $derived(data.bookings.length);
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
