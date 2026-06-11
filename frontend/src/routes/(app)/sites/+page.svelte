<script lang="ts">
    import {
        buildCsvFilename,
        downloadCsv,
        short,
        statusBadge,
    } from "$lib/utils";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";

    let { data, form } = $props();
    const isAdmin = $derived((data as any).role === "admin");
    const isSiteManager = $derived((data as any).role === "site_manager");
    const canCreateGate = $derived(isAdmin || isSiteManager);
    const canSimulateLpr = $derived(
        (data as any).role === "admin" || (data as any).role === "operator",
    );

    // Site creation form
    let siteName = $state("");
    let siteDesc = $state("");
    let siteTotalSlots = $state(0);
    let showSiteForm = $state(false);

    // Gate creation form
    let gateName = $state("");
    let gateDoorId = $state("");
    let gateDeviceId = $state("");
    let gateDirection = $state("entry");
    let showGateForm = $state(false);

    // LPR simulation
    let simPlate = $state("");
    let simDirection = $state("entry");
    let simDoorId = $state("");
    let showSimForm = $state(false);

    // Selected site
    let selectedSiteId = $state("");
    let capacitySlots = $state(0);

    // Per-site UniFi config (admin)
    let unifiUrl = $state("");
    let unifiApiBaseUrl = $state("");
    let unifiWsUrl = $state("");
    let unifiUnlockUrlTemplate = $state("");
    let unifiApiToken = $state("");

    $effect(() => {
        selectedSiteId = data.selectedSiteId ?? "";
        const selected = data.sites.find((s: any) => s.ID === selectedSiteId);
        capacitySlots = Number(selected?.TotalSlots ?? 0);

        const cfg = (data as any).siteUnifiConfig ?? {};
        unifiUrl = String(cfg.unifi_url ?? "");
        unifiApiBaseUrl = String(cfg.unifi_api_base_url ?? "");
        unifiWsUrl = String(cfg.unifi_ws_url ?? "");
        unifiUnlockUrlTemplate = String(cfg.unifi_unlock_url_template ?? "");
        unifiApiToken = "";
    });

    function switchSite(id: string) {
        selectedSiteId = id;
        goto(`/sites?site_id=${id}`, { replaceState: true, noScroll: true });
    }

    function exportSitesCsv() {
        const rows = (data.sites as any[]).map((site) => {
            const base = [
                site.Name,
                site.Description ?? "",
                site.TotalSlots ?? 0,
            ];
            if (isAdmin) {
                base.unshift(site.ID);
            }
            return base;
        });
        const filename = buildCsvFilename("sites", {});
        const headers = ["name", "description", "total_slots"];
        if (isAdmin) {
            headers.unshift("site_id");
        }
        downloadCsv(filename, headers, rows);
    }

    function exportGatesCsv() {
        const rows = (data.gates as any[]).map((gate) => {
            const base = [gate.Name, gate.Direction, gate.Status];
            if (isAdmin) {
                base.unshift(
                    gate.ID,
                    gate.SiteID,
                    gate.UnifiDeviceID ?? "",
                    gate.UnifiDoorID,
                );
            }
            return base;
        });
        const selectedSiteName = data.sites.find(
            (s: any) => s.ID === selectedSiteId,
        )?.Name;
        const filename = buildCsvFilename("gates", {
            site: selectedSiteName ?? "selected-site",
        });
        const headers = ["name", "direction", "status"];
        if (isAdmin) {
            headers.unshift(
                "gate_id",
                "site_id",
                "unifi_device_id",
                "unifi_door_id",
            );
        }
        downloadCsv(filename, headers, rows);
    }

    // Pre-fill door ID for simulation from first gate
    const firstGateDoorId = $derived(
        data.gates[0] ? (data.gates[0] as any).UnifiDoorID : "",
    );

    $effect(() => {
        if (form?.ok) {
            showSiteForm = false;
            showGateForm = false;
            if (form.action !== "simulateLpr") showSimForm = false;
        }
    });
</script>

<svelte:head><title>Sites & Gates — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-6">
    <div class="flex items-center justify-between">
        <h1 class="text-xl font-semibold text-slate-900">Sites & Gates</h1>
        <div class="flex items-center gap-2">
            <button
                type="button"
                onclick={exportSitesCsv}
                disabled={data.sites.length === 0}
                class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
            >
                <i class="ri-file-download-line mr-1"></i>Export Sites
            </button>
            <button
                type="button"
                onclick={exportGatesCsv}
                disabled={!selectedSiteId || data.gates.length === 0}
                class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
            >
                <i class="ri-file-download-line mr-1"></i>Export Gates
            </button>
            {#if isAdmin}
                <button
                    onclick={() => (showSiteForm = !showSiteForm)}
                    class="flex items-center gap-2 rounded-lg bg-cyan-600 px-4 py-2 text-sm font-medium text-white hover:bg-cyan-700 transition-colors"
                >
                    <i class={showSiteForm ? "ri-close-line" : "ri-add-line"}
                    ></i>
                    {showSiteForm ? "Cancel" : "New Site"}
                </button>
            {/if}
        </div>
    </div>

    <!-- Notifications -->
    {#if form?.error}
        <div
            class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"
        >
            <i class="ri-error-warning-line mr-1"></i>{form.error}
        </div>
    {/if}
    {#if form?.ok && form?.message}
        <div
            class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"
        >
            <i class="ri-checkbox-circle-line mr-1"></i>{form.message}
        </div>
    {/if}
    {#if form?.ok && form?.action === "simulateLpr"}
        <div
            class="rounded-lg bg-cyan-50 border border-cyan-200 px-4 py-3 text-sm text-cyan-800"
        >
            <i class="ri-radar-line mr-1"></i>LPR event queued — check Sessions
            for the result.
        </div>
    {/if}
    {#if form?.ok && (form?.action === "createSite" || form?.action === "createGate" || form?.action === "unlockGate" || form?.action === "updateCapacity" || form?.action === "updateSiteUnifiConfig")}
        <div
            class="rounded-lg bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800"
        >
            <i class="ri-checkbox-circle-line mr-1"></i>
            {form.action === "createSite"
                ? "Site created."
                : form.action === "createGate"
                  ? "Gate created."
                  : form.action === "updateSiteUnifiConfig"
                    ? "UniFi config updated."
                    : form.action === "updateCapacity"
                      ? "Capacity updated."
                      : "Gate unlock command sent."}
        </div>
    {/if}

    <!-- Create site form -->
    {#if isAdmin && showSiteForm}
        <div class="bg-white rounded-xl border shadow-sm p-5">
            <h2 class="font-semibold text-slate-800 mb-4">Create Site</h2>
            <form
                method="POST"
                action="?/createSite"
                class="grid grid-cols-1 md:grid-cols-4 gap-4 items-end"
            >
                <div>
                    <label
                        for="site-name"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Name *</label
                    >
                    <input
                        id="site-name"
                        type="text"
                        name="name"
                        bind:value={siteName}
                        required
                        placeholder="North Car Park"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div>
                    <label
                        for="site-description"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Description</label
                    >
                    <input
                        id="site-description"
                        type="text"
                        name="description"
                        bind:value={siteDesc}
                        placeholder="Optional description"
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <div>
                    <label
                        for="site-total-slots"
                        class="block text-xs font-medium text-slate-600 mb-1"
                        >Total slots</label
                    >
                    <input
                        id="site-total-slots"
                        type="number"
                        min="0"
                        name="total_slots"
                        bind:value={siteTotalSlots}
                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                    />
                </div>
                <button
                    type="submit"
                    class="rounded-lg bg-slate-900 px-5 py-2 text-sm font-medium text-white hover:bg-slate-800 transition-colors"
                >
                    Create Site
                </button>
            </form>
        </div>
    {/if}

    <div class="grid lg:grid-cols-3 gap-6">
        <!-- Sites list -->
        <div class="bg-white rounded-xl border shadow-sm">
            <div class="px-5 py-4 border-b">
                <h2 class="font-semibold text-slate-800">
                    Sites ({data.sites.length})
                </h2>
            </div>
            <ul class="divide-y">
                {#each data.sites as site}
                    <li>
                        <button
                            onclick={() => switchSite((site as any).ID)}
                            class="w-full text-left px-5 py-3.5 hover:bg-slate-50 transition-colors
                                   {selectedSiteId === (site as any).ID
                                ? 'bg-cyan-50 border-l-4 border-cyan-500'
                                : ''}"
                        >
                            <div class="font-medium text-sm text-slate-800">
                                {(site as any).Name}
                            </div>
                            <div class="text-xs text-cyan-700 mt-0.5">
                                Total slots: {(site as any).TotalSlots ?? 0}
                            </div>
                            {#if (site as any).Description}
                                <div class="text-xs text-slate-500 mt-0.5">
                                    {(site as any).Description}
                                </div>
                            {/if}
                            {#if isAdmin}
                                <div
                                    class="text-xs text-slate-400 mt-0.5 font-mono"
                                >
                                    {short((site as any).ID)}
                                </div>
                            {/if}
                        </button>
                    </li>
                {:else}
                    <li class="px-5 py-8 text-center text-slate-400 text-sm">
                        <i class="ri-map-pin-line text-2xl block mb-2"></i>
                        No sites yet — create one above
                    </li>
                {/each}
            </ul>
        </div>

        <!-- Gates for selected site -->
        <div class="lg:col-span-2 space-y-4">
            {#if selectedSiteId}
                <div class="bg-white rounded-xl border shadow-sm">
                    <div
                        class="px-5 py-4 border-b flex items-center justify-between"
                    >
                        <h2 class="font-semibold text-slate-800">
                            Gates
                            <span
                                class="ml-2 text-xs font-normal text-slate-500"
                            >
                                {data.sites.find(
                                    (s: any) => s.ID === selectedSiteId,
                                )?.Name ?? ""}
                            </span>
                        </h2>
                        {#if canCreateGate}
                            <button
                                onclick={() => (showGateForm = !showGateForm)}
                                class="flex items-center gap-1 rounded-lg border px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 transition-colors"
                            >
                                <i
                                    class={showGateForm
                                        ? "ri-close-line"
                                        : "ri-add-line"}
                                ></i>
                                {showGateForm ? "Cancel" : "Add Gate"}
                            </button>
                        {/if}
                    </div>

                    {#if isAdmin}
                        <div class="px-5 py-4 border-b bg-slate-50">
                            <form
                                method="POST"
                                action="?/updateCapacity"
                                class="flex flex-col sm:flex-row sm:items-end gap-3"
                            >
                                <input
                                    type="hidden"
                                    name="site_id"
                                    value={selectedSiteId}
                                />
                                <div>
                                    <label
                                        for="capacity-slots"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >Total slots for this site</label
                                    >
                                    <input
                                        id="capacity-slots"
                                        type="number"
                                        min="0"
                                        name="total_slots"
                                        bind:value={capacitySlots}
                                        class="w-full sm:w-48 rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>
                                <button
                                    type="submit"
                                    class="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm text-slate-700 hover:bg-slate-100 transition-colors"
                                >
                                    Update capacity
                                </button>
                            </form>
                        </div>

                        <div class="px-5 py-4 border-b bg-white">
                            <h3
                                class="text-sm font-semibold text-slate-800 mb-3"
                            >
                                Site UniFi Configuration
                            </h3>
                            <form
                                method="POST"
                                action="?/updateSiteUnifiConfig"
                                class="grid grid-cols-1 md:grid-cols-2 gap-3"
                            >
                                <input
                                    type="hidden"
                                    name="site_id"
                                    value={selectedSiteId}
                                />

                                <div>
                                    <label
                                        for="unifi-url"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi URL</label
                                    >
                                    <input
                                        id="unifi-url"
                                        type="text"
                                        name="unifi_url"
                                        bind:value={unifiUrl}
                                        placeholder="https://192.168.7.1:12445"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>

                                <div>
                                    <label
                                        for="unifi-api-base-url"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi API Base URL</label
                                    >
                                    <input
                                        id="unifi-api-base-url"
                                        type="text"
                                        name="unifi_api_base_url"
                                        bind:value={unifiApiBaseUrl}
                                        placeholder="https://192.168.7.1:12445/api/v1/developer"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>

                                <div>
                                    <label
                                        for="unifi-ws-url"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi WS URL</label
                                    >
                                    <input
                                        id="unifi-ws-url"
                                        type="text"
                                        name="unifi_ws_url"
                                        bind:value={unifiWsUrl}
                                        placeholder="wss://192.168.7.1:12445/api/v1/developer/devices/notifications"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>

                                <div>
                                    <label
                                        for="unifi-unlock-url-template"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi Unlock URL Template</label
                                    >
                                    <input
                                        id="unifi-unlock-url-template"
                                        type="text"
                                        name="unifi_unlock_url_template"
                                        bind:value={unifiUnlockUrlTemplate}
                                        placeholder="https://192.168.7.1:12445/api/v1/developer/doors/%s/unlock"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>

                                <div class="md:col-span-2">
                                    <label
                                        for="unifi-api-token"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi API Token</label
                                    >
                                    <input
                                        id="unifi-api-token"
                                        type="password"
                                        name="unifi_api_token"
                                        bind:value={unifiApiToken}
                                        placeholder="Leave blank to keep existing token"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                    <p class="mt-1 text-xs text-slate-500">
                                        Token is stored server-side. Leave blank
                                        to keep the current token.
                                    </p>
                                </div>

                                <div class="md:col-span-2">
                                    <button
                                        type="submit"
                                        class="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm text-slate-700 hover:bg-slate-100 transition-colors"
                                    >
                                        Save UniFi Configuration
                                    </button>
                                </div>
                            </form>
                        </div>
                    {/if}

                    {#if canCreateGate && showGateForm}
                        <div class="px-5 py-4 border-b bg-slate-50">
                            <form
                                method="POST"
                                action="?/createGate"
                                class="grid grid-cols-1 md:grid-cols-2 gap-3"
                            >
                                <input
                                    type="hidden"
                                    name="site_id"
                                    value={selectedSiteId}
                                />
                                <div>
                                    <label
                                        for="gate-name"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >Gate Name *</label
                                    >
                                    <input
                                        id="gate-name"
                                        type="text"
                                        name="name"
                                        bind:value={gateName}
                                        required
                                        placeholder="Entry Gate A"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>
                                <div>
                                    <label
                                        for="gate-door-id"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi Door ID *</label
                                    >
                                    <input
                                        id="gate-door-id"
                                        type="text"
                                        name="unifi_door_id"
                                        bind:value={gateDoorId}
                                        required
                                        placeholder="door-entry-01"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>
                                <div>
                                    <label
                                        for="gate-device-id"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >UniFi Device ID</label
                                    >
                                    <input
                                        id="gate-device-id"
                                        type="text"
                                        name="unifi_device_id"
                                        bind:value={gateDeviceId}
                                        placeholder="device-001"
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    />
                                </div>
                                <div>
                                    <label
                                        for="gate-direction"
                                        class="block text-xs font-medium text-slate-600 mb-1"
                                        >Direction</label
                                    >
                                    <select
                                        id="gate-direction"
                                        name="direction"
                                        bind:value={gateDirection}
                                        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                    >
                                        <option value="entry">Entry</option>
                                        <option value="exit">Exit</option>
                                        <option value="both">Both</option>
                                    </select>
                                </div>
                                <div class="md:col-span-2">
                                    <button
                                        type="submit"
                                        class="rounded-lg bg-slate-900 px-5 py-2 text-sm font-medium text-white hover:bg-slate-800 transition-colors"
                                    >
                                        Add Gate
                                    </button>
                                </div>
                            </form>
                        </div>
                    {/if}

                    <div class="overflow-x-auto">
                        <table class="w-full text-sm">
                            <thead>
                                <tr
                                    class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"
                                >
                                    <th class="px-4 py-3">Name</th>
                                    {#if isAdmin}
                                        <th class="px-4 py-3">Door ID</th>
                                    {/if}
                                    <th class="px-4 py-3">Direction</th>
                                    <th class="px-4 py-3">Status</th>
                                    <th class="px-4 py-3">Actions</th>
                                </tr>
                            </thead>
                            <tbody class="divide-y divide-slate-100">
                                {#each data.gates as gate}
                                    <tr
                                        class="hover:bg-slate-50 transition-colors"
                                    >
                                        <td
                                            class="px-4 py-3 font-medium text-slate-800"
                                            >{(gate as any).Name}</td
                                        >
                                        {#if isAdmin}
                                            <td
                                                class="px-4 py-3 font-mono text-xs text-slate-600"
                                                >{(gate as any).UnifiDoorID}</td
                                            >
                                        {/if}
                                        <td class="px-4 py-3">
                                            <span
                                                class="inline-flex px-2 py-0.5 rounded text-xs bg-slate-100 text-slate-700 font-medium"
                                            >
                                                {(gate as any).Direction}
                                            </span>
                                        </td>
                                        <td class="px-4 py-3">
                                            <span
                                                class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                                    (gate as any).Status,
                                                )}"
                                            >
                                                {(gate as any).Status ??
                                                    "unknown"}
                                            </span>
                                        </td>
                                        <td class="px-4 py-3">
                                            <form
                                                method="POST"
                                                action="?/unlockGate"
                                            >
                                                <input
                                                    type="hidden"
                                                    name="id"
                                                    value={(gate as any).ID}
                                                />
                                                <input
                                                    type="hidden"
                                                    name="reason"
                                                    value="Manual admin unlock"
                                                />
                                                <button
                                                    type="submit"
                                                    class="text-xs rounded-lg border border-slate-300 text-slate-600 px-2.5 py-1 hover:bg-slate-100 transition-colors"
                                                >
                                                    <i
                                                        class="ri-lock-unlock-line mr-0.5"
                                                    ></i>Unlock
                                                </button>
                                            </form>
                                        </td>
                                    </tr>
                                {:else}
                                    <tr>
                                        <td
                                            colspan={isAdmin ? 5 : 4}
                                            class="px-4 py-8 text-center text-slate-400 text-sm"
                                        >
                                            <i
                                                class="ri-door-line text-2xl block mb-2"
                                            ></i>
                                            No gates for this site
                                        </td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                </div>

                {#if canSimulateLpr}
                    <!-- LPR Simulation (noop mode only) -->
                    <div class="bg-white rounded-xl border shadow-sm">
                        <div
                            class="px-5 py-4 border-b flex items-center justify-between"
                        >
                            <div>
                                <h2 class="font-semibold text-slate-800">
                                    LPR Simulation
                                </h2>
                                <p class="text-xs text-slate-500 mt-0.5">
                                    Noop mode only — injects a fake camera event
                                </p>
                            </div>
                            <button
                                onclick={() => (showSimForm = !showSimForm)}
                                class="flex items-center gap-1 rounded-lg border px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 transition-colors"
                            >
                                <i class="ri-radar-line mr-0.5"></i>
                                {showSimForm ? "Hide" : "Simulate"}
                            </button>
                        </div>
                        {#if showSimForm}
                            <div class="p-5">
                                <form
                                    method="POST"
                                    action="?/simulateLpr"
                                    class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3 items-end"
                                >
                                    <div>
                                        <label
                                            for="sim-plate"
                                            class="block text-xs font-medium text-slate-600 mb-1"
                                            >License Plate *</label
                                        >
                                        <input
                                            id="sim-plate"
                                            type="text"
                                            name="license_plate"
                                            bind:value={simPlate}
                                            required
                                            placeholder="AB-123-CD"
                                            class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                        />
                                    </div>
                                    <div>
                                        <label
                                            for="sim-direction"
                                            class="block text-xs font-medium text-slate-600 mb-1"
                                            >Direction</label
                                        >
                                        <select
                                            id="sim-direction"
                                            name="direction"
                                            bind:value={simDirection}
                                            class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                        >
                                            <option value="entry">Entry</option>
                                            <option value="exit">Exit</option>
                                        </select>
                                    </div>
                                    <div>
                                        <label
                                            for="sim-door-id"
                                            class="block text-xs font-medium text-slate-600 mb-1"
                                            >UniFi Door ID *</label
                                        >
                                        <input
                                            id="sim-door-id"
                                            type="text"
                                            name="unifi_door_id"
                                            bind:value={simDoorId}
                                            placeholder={firstGateDoorId ||
                                                "door-entry-01"}
                                            class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                                        />
                                    </div>
                                    <button
                                        type="submit"
                                        class="rounded-lg bg-cyan-600 px-4 py-2 text-sm font-medium text-white hover:bg-cyan-700 transition-colors"
                                    >
                                        <i class="ri-send-plane-line mr-1"
                                        ></i>Fire Event
                                    </button>
                                </form>
                                {#if isAdmin && data.gates.length > 0}
                                    <div class="mt-3 text-xs text-slate-500">
                                        Gate door IDs on this site:
                                        {#each data.gates as gate}
                                            <code
                                                class="ml-1 bg-slate-100 px-1 rounded font-mono"
                                                >{(gate as any)
                                                    .UnifiDoorID}</code
                                            >
                                        {/each}
                                    </div>
                                {/if}
                            </div>
                        {/if}
                    </div>
                {/if}
            {:else}
                <div
                    class="bg-white rounded-xl border shadow-sm p-12 text-center text-slate-400"
                >
                    <i class="ri-map-pin-line text-3xl block mb-3"></i>
                    Select a site to view its gates
                </div>
            {/if}
        </div>
    </div>
</div>
