<script lang="ts">
    import {
        buildCsvFilename,
        downloadCsv,
        fmtDate,
        short,
        statusBadge,
        siteName,
    } from "$lib/utils";

    let { data, form } = $props();
    const role = $derived((data as any).role ?? "");
    const canCreate = $derived(
        role === "admin" || role === "site_manager" || role === "user",
    );

    let q = $state("");
    let status = $state("");
    let siteId = $state("");

    let showCreate = $state(false);

    // Default times: now → +24h
    const nowIso = new Date().toISOString().slice(0, 16);
    const plusDay = new Date(Date.now() + 86400000).toISOString().slice(0, 16);
    let validFrom = $state(nowIso);
    let validUntil = $state(plusDay);
    let plate = $state("");
    let visitorName = $state("");
    let visitorEmail = $state("");
    let newSiteId = $state("");

    const total = $derived(data.invitations.length);

    function exportInvitationsCsv() {
        const rows = (data.invitations as any[]).map((inv) => {
            const base = [
                inv.LicensePlate,
                inv.VisitorName ?? "",
                inv.VisitorEmail ?? "",
                siteName(data.sites, inv.SiteID),
                inv.ValidFrom,
                inv.ValidUntil,
                inv.Status,
            ];
            if (role === "admin") {
                base.unshift(inv.ID);
                base.push(inv.Token ?? "");
            }
            return base;
        });
        const filename = buildCsvFilename("invitations", {
            site: siteName(data.sites, siteId),
            q,
            status,
        });
        const headers = [
            "license_plate",
            "visitor_name",
            "visitor_email",
            "site",
            "valid_from",
            "valid_until",
            "status",
        ];
        if (role === "admin") {
            headers.unshift("invitation_id");
            headers.push("token");
        }
        downloadCsv(filename, headers, rows);
    }

    function acceptLink(token: string) {
        return `${typeof window !== "undefined" ? window.location.origin : ""}/api/v1/invitations/accept/${token}`;
    }

    $effect(() => {
        q = data.filters.q ?? "";
        status = data.filters.status ?? "";
        siteId = data.filters.site_id ?? "";
        if (!newSiteId) {
            newSiteId = data.sites[0]?.ID ?? "";
        }
    });

    // Show create panel after successful creation
    $effect(() => {
        if (form?.ok) {
            showCreate = false;
            visitorName = "";
            visitorEmail = "";
            plate = "";
        }
    });
</script>

<svelte:head><title>Invitations — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">Invitations</h1>
            <p class="text-sm text-slate-500 mt-0.5">
                {total} result{total !== 1 ? "s" : ""}
            </p>
        </div>
        <div class="flex items-center gap-2">
            <button
                type="button"
                onclick={exportInvitationsCsv}
                disabled={!siteId || data.invitations.length === 0}
                class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
            >
                <i class="ri-file-download-line mr-1"></i>Export CSV
            </button>
            {#if canCreate}
                <button
                    onclick={() => (showCreate = !showCreate)}
                    class="flex items-center gap-2 rounded-lg bg-cyan-600 px-4 py-2 text-sm font-medium text-white hover:bg-cyan-700 transition-colors"
                >
                    <i class={showCreate ? "ri-close-line" : "ri-add-line"}></i>
                    {showCreate ? "Cancel" : "New Invitation"}
                </button>
            {/if}
        </div>
    </div>

    <!-- Notification -->
    {#if form?.error}
        <div
            class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"
        >
            <i class="ri-error-warning-line mr-1"></i>{form.error}
        </div>
    {/if}
    {#if form?.ok && form?.token && role === "admin"}
        <div
            class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"
        >
            <i class="ri-checkbox-circle-line mr-1"></i>
            Invitation created. Accept token:
            <code class="ml-1 font-mono bg-green-100 px-1 rounded"
                >{form.token}</code
            >
        </div>
    {/if}
    {#if form?.ok && role !== "admin"}
        <div
            class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"
        >
            <i class="ri-checkbox-circle-line mr-1"></i>Invitation created.
        </div>
    {/if}

    {#if canCreate && showCreate}
        <div class="bg-white rounded-xl border shadow-sm p-5">
            <h2 class="font-semibold text-slate-800 mb-4">Create Invitation</h2>
            <form
                method="POST"
                action="?/create"
                class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4"
            >
                <div>
                    <label
                        for="inv-visitor-name"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Visitor Name</label
                    >
                    <input
                        id="inv-visitor-name"
                        type="text"
                        name="visitor_name"
                        bind:value={visitorName}
                        placeholder="Optional"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div>
                    <label
                        for="inv-visitor-email"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Visitor Email *</label
                    >
                    <input
                        id="inv-visitor-email"
                        type="email"
                        name="visitor_email"
                        bind:value={visitorEmail}
                        required
                        placeholder="visitor@example.com"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div>
                    <label
                        for="inv-plate"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >License Plate *</label
                    >
                    <input
                        id="inv-plate"
                        type="text"
                        name="license_plate"
                        bind:value={plate}
                        required
                        placeholder="AB-123-CD"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div>
                    <label
                        for="inv-site"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Site *</label
                    >
                    <select
                        id="inv-site"
                        name="site_id"
                        bind:value={newSiteId}
                        required
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    >
                        {#each data.sites as site}
                            <option value={site.ID}>{site.Name}</option>
                        {/each}
                    </select>
                </div>
                <div>
                    <label
                        for="inv-valid-from"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Valid From *</label
                    >
                    <input
                        id="inv-valid-from"
                        type="datetime-local"
                        name="valid_from"
                        bind:value={validFrom}
                        required
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div>
                    <label
                        for="inv-valid-until"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Valid Until *</label
                    >
                    <input
                        id="inv-valid-until"
                        type="datetime-local"
                        name="valid_until"
                        bind:value={validUntil}
                        required
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div class="flex items-end">
                    <button
                        type="submit"
                        class="rounded-lg bg-slate-900 px-5 py-2 text-sm font-medium text-white hover:bg-slate-800 transition-colors"
                    >
                        Create
                    </button>
                </div>
            </form>
        </div>
    {/if}

    <!-- Filters -->
    <form method="GET" class="bg-white rounded-xl border shadow-sm p-4">
        <div class="grid grid-cols-2 md:grid-cols-4 gap-3 items-end">
            <div class="col-span-2 md:col-span-1">
                <label
                    for="inv-search"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Search plate / name / email</label
                >
                <input
                    id="inv-search"
                    type="text"
                    name="q"
                    bind:value={q}
                    placeholder="Search…"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="inv-status"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Status</label
                >
                <select
                    id="inv-status"
                    name="status"
                    bind:value={status}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">All</option>
                    <option value="pending">Pending</option>
                    <option value="accepted">Accepted</option>
                    <option value="expired">Expired</option>
                    <option value="revoked">Revoked</option>
                </select>
            </div>

            <div>
                <label
                    for="inv-site-filter"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Site</label
                >
                <select
                    id="inv-site-filter"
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

            <div class="flex gap-2">
                <button
                    type="submit"
                    class="flex-1 rounded-lg bg-slate-900 px-3 py-2 text-sm text-white font-medium hover:bg-slate-800 transition-colors"
                >
                    <i class="ri-filter-line mr-1"></i>Filter
                </button>
                <a
                    href="/invitations"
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
                            <th class="px-4 py-3">Plate</th>
                            <th class="px-4 py-3">Visitor</th>
                            <th class="px-4 py-3">Site</th>
                            <th class="px-4 py-3">Valid From</th>
                            <th class="px-4 py-3">Valid Until</th>
                            <th class="px-4 py-3">Status</th>
                            {#if role === "admin"}
                                <th class="px-4 py-3">Token</th>
                            {/if}
                            <th class="px-4 py-3">Actions</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-100">
                        {#each data.invitations as inv}
                            <tr class="hover:bg-slate-50 transition-colors">
                                <td
                                    class="px-4 py-3 font-mono font-semibold text-sm"
                                    >{(inv as any).LicensePlate}</td
                                >
                                <td class="px-4 py-3 text-slate-600">
                                    {(inv as any).VisitorName || "—"}
                                    {#if (inv as any).VisitorEmail}
                                        <div class="text-xs text-slate-400">
                                            {(inv as any).VisitorEmail}
                                        </div>
                                    {/if}
                                </td>
                                <td class="px-4 py-3 text-slate-700"
                                    >{siteName(
                                        data.sites,
                                        (inv as any).SiteID,
                                    )}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-600 whitespace-nowrap"
                                    >{fmtDate((inv as any).ValidFrom)}</td
                                >
                                <td
                                    class="px-4 py-3 text-slate-600 whitespace-nowrap"
                                    >{fmtDate((inv as any).ValidUntil)}</td
                                >
                                <td class="px-4 py-3">
                                    <span
                                        class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                            (inv as any).Status,
                                        )}"
                                    >
                                        {(inv as any).Status}
                                    </span>
                                </td>
                                {#if role === "admin"}
                                    <td class="px-4 py-3">
                                        {#if (inv as any).Token}
                                            <span
                                                class="font-mono text-xs text-slate-500"
                                                title={(inv as any).Token}
                                            >
                                                {short((inv as any).Token)}
                                            </span>
                                        {:else}
                                            <span class="text-slate-300">—</span
                                            >
                                        {/if}
                                    </td>
                                {/if}
                                <td class="px-4 py-3">
                                    {#if canCreate && (inv as any).Status === "pending"}
                                        <form method="POST" action="?/revoke">
                                            <input
                                                type="hidden"
                                                name="id"
                                                value={(inv as any).ID}
                                            />
                                            <button
                                                type="submit"
                                                class="text-xs rounded-lg border border-red-300 text-red-600 px-2.5 py-1 hover:bg-red-50 transition-colors"
                                            >
                                                Revoke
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
                                    colspan={role === "admin" ? 8 : 7}
                                    class="px-4 py-12 text-center text-slate-400"
                                >
                                    <i
                                        class="ri-mail-send-line text-2xl block mb-2"
                                    ></i>
                                    No invitations match the current filters
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            {#if data.invitations.length === 50}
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
            Choose a site to view invitations
        </div>
    {/if}
</div>
