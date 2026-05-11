<script lang="ts">
    import {
        buildCsvFilename,
        downloadCsv,
        fmtDate,
        statusBadge,
        short,
        siteName,
    } from "$lib/utils";

    let { data } = $props();
    const isAdmin = $derived((data as any).role === "admin");

    let name = $state("");
    let licensePlate = $state("");
    let siteId = $state("");
    let status = $state("");
    let from = $state("");
    let to = $state("");

    $effect(() => {
        name = data.filters.name ?? "";
        licensePlate = data.filters.license_plate ?? "";
        siteId = data.filters.site_id ?? "";
        status = data.filters.status ?? "";
        from = data.filters.from ?? "";
        to = data.filters.to ?? "";
    });

    const total = $derived(data.people.length);
    const active = $derived(
        data.people.filter((p: any) => p.session_status === "active").length,
    );

    function exportPeopleCsv() {
        const rows = (data.people as any[]).map((p) => {
            const base = [
                p.type,
                p.name,
                p.email ?? "",
                p.license_plate,
                siteName(data.sites, p.site_id),
                p.entry_at,
                p.exit_at ?? "",
                p.session_status,
                p.session_source,
            ];
            if (isAdmin) {
                base.push(p.user_id ?? "", p.session_id ?? "");
            }
            return base;
        });
        const filename = buildCsvFilename("users-visitors", {
            name,
            license_plate: licensePlate,
            site: siteName(data.sites, siteId),
            status,
            from,
            to,
        });
        const headers = [
            "type",
            "name",
            "email",
            "license_plate",
            "site",
            "entry_at",
            "exit_at",
            "session_status",
            "session_source",
        ];
        if (isAdmin) {
            headers.push("user_id", "session_id");
        }
        downloadCsv(filename, headers, rows);
    }
</script>

<svelte:head><title>Users & Visitors — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">
                Users & Visitors
            </h1>
            <p class="text-sm text-slate-500 mt-0.5">
                {total} sessions shown · {active} active
            </p>
        </div>
        <button
            type="button"
            onclick={exportPeopleCsv}
            disabled={data.people.length === 0}
            class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
        >
            <i class="ri-file-download-line mr-1"></i>Export CSV
        </button>
    </div>

    <form method="GET" class="bg-white rounded-xl border shadow-sm p-4">
        <div
            class="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-6 gap-3 items-end"
        >
            <div>
                <label
                    for="people-name"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Name or Email</label
                >
                <input
                    id="people-name"
                    type="text"
                    name="name"
                    bind:value={name}
                    placeholder="Search person"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="people-plate"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >License Plate</label
                >
                <input
                    id="people-plate"
                    type="text"
                    name="license_plate"
                    bind:value={licensePlate}
                    placeholder="ABC-123"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="people-site"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Site</label
                >
                <select
                    id="people-site"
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
                    for="people-status"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Session Status</label
                >
                <select
                    id="people-status"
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
                    for="people-from"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >From</label
                >
                <input
                    id="people-from"
                    type="date"
                    name="from"
                    bind:value={from}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="people-to"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >To</label
                >
                <input
                    id="people-to"
                    type="date"
                    name="to"
                    bind:value={to}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>
        </div>

        <div class="mt-3 flex gap-2">
            <button
                type="submit"
                class="rounded-lg bg-slate-900 px-3 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"
            >
                <i class="ri-filter-line mr-1"></i>Filter
            </button>
            <a
                href="/people"
                class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors"
            >
                Clear
            </a>
        </div>
    </form>

    <div class="bg-white rounded-xl border shadow-sm overflow-hidden">
        <div class="overflow-x-auto">
            <table class="w-full text-sm">
                <thead>
                    <tr
                        class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"
                    >
                        <th class="px-4 py-3">Type</th>
                        <th class="px-4 py-3">Name</th>
                        <th class="px-4 py-3">License Plate</th>
                        <th class="px-4 py-3">Site</th>
                        <th class="px-4 py-3">Entry</th>
                        <th class="px-4 py-3">Exit</th>
                        <th class="px-4 py-3">Status</th>
                        {#if isAdmin}
                            <th class="px-4 py-3">Session</th>
                        {/if}
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                    {#each data.people as p}
                        <tr class="hover:bg-slate-50 transition-colors">
                            <td class="px-4 py-3">
                                <span
                                    class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {p.type ===
                                    'user'
                                        ? 'bg-blue-100 text-blue-700'
                                        : 'bg-amber-100 text-amber-700'}"
                                >
                                    {p.type}
                                </span>
                            </td>
                            <td class="px-4 py-3">
                                <div class="font-medium text-slate-800">
                                    {(p as any).name}
                                </div>
                                {#if (p as any).email}
                                    <div class="text-xs text-slate-500">
                                        {(p as any).email}
                                    </div>
                                {/if}
                            </td>
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-600"
                                >{(p as any).license_plate}</td
                            >
                            <td class="px-4 py-3 text-slate-700"
                                >{siteName(data.sites, (p as any).site_id)}</td
                            >
                            <td
                                class="px-4 py-3 whitespace-nowrap text-slate-600"
                                >{fmtDate((p as any).entry_at)}</td
                            >
                            <td
                                class="px-4 py-3 whitespace-nowrap text-slate-600"
                                >{fmtDate((p as any).exit_at)}</td
                            >
                            <td class="px-4 py-3">
                                <span
                                    class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                        (p as any).session_status,
                                    )}"
                                >
                                    {(p as any).session_status}
                                </span>
                            </td>
                            {#if isAdmin}
                                <td
                                    class="px-4 py-3 font-mono text-xs text-slate-500"
                                    title={(p as any).session_id}
                                >
                                    {short((p as any).session_id)}
                                </td>
                            {/if}
                        </tr>
                    {:else}
                        <tr>
                            <td
                                colspan={isAdmin ? 8 : 7}
                                class="px-4 py-12 text-center text-slate-400"
                            >
                                <i class="ri-team-line text-2xl block mb-2"></i>
                                No users or visitors match the current filters
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    </div>
</div>
