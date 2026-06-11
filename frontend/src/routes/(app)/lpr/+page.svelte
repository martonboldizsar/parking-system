<script lang="ts">
    import { buildCsvFilename, downloadCsv, fmtDate, short } from "$lib/utils";

    let { data } = $props();

    let q = $state("");
    let outcome = $state("");

    $effect(() => {
        q = data.filters.q ?? "";
        outcome = data.filters.outcome ?? "";
    });

    const total = $derived(data.records.length);
    const opened = $derived(
        data.records.filter((r: any) => r.outcome === "opened").length,
    );
    const denied = $derived(
        data.records.filter((r: any) => r.outcome === "denied").length,
    );
    const openFailed = $derived(
        data.records.filter((r: any) => r.outcome === "open_failed").length,
    );

    function outcomeBadge(v: string) {
        if (v === "opened") return "bg-green-100 text-green-800";
        if (v === "denied") return "bg-amber-100 text-amber-800";
        return "bg-red-100 text-red-800";
    }

    function exportCsv() {
        const rows = (data.records as any[]).map((r) => [
            r.occurredAt,
            r.plate,
            r.outcome,
            r.reason,
            r.sourceEventType,
            r.sourceSystem,
            r.entityID,
            r.eventID,
        ]);
        const filename = buildCsvFilename("lpr-monitor", { q, outcome });
        downloadCsv(
            filename,
            [
                "occurred_at",
                "plate",
                "outcome",
                "reason",
                "source_event_type",
                "source_system",
                "entity_id",
                "event_id",
            ],
            rows,
        );
    }
</script>

<svelte:head><title>LPR Monitor - ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">LPR Monitor</h1>
            <p class="text-sm text-slate-500 mt-0.5">
                {total} plate reads in recent audit window
            </p>
        </div>
        <button
            type="button"
            onclick={exportCsv}
            disabled={data.records.length === 0}
            class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
        >
            <i class="ri-file-download-line mr-1"></i>Export CSV
        </button>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div class="bg-white rounded-xl border p-4">
            <p class="text-xs text-slate-500">Opened</p>
            <p class="text-2xl font-semibold text-green-700">{opened}</p>
        </div>
        <div class="bg-white rounded-xl border p-4">
            <p class="text-xs text-slate-500">Denied</p>
            <p class="text-2xl font-semibold text-amber-700">{denied}</p>
        </div>
        <div class="bg-white rounded-xl border p-4">
            <p class="text-xs text-slate-500">Open Failed</p>
            <p class="text-2xl font-semibold text-red-700">{openFailed}</p>
        </div>
    </div>

    <form method="GET" class="bg-white rounded-xl border shadow-sm p-4">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-3 items-end">
            <div class="md:col-span-2">
                <label
                    for="lpr-q"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Search</label
                >
                <input
                    id="lpr-q"
                    type="text"
                    name="q"
                    bind:value={q}
                    placeholder="Plate, reason, event id..."
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>
            <div>
                <label
                    for="lpr-outcome"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Outcome</label
                >
                <select
                    id="lpr-outcome"
                    name="outcome"
                    bind:value={outcome}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">All</option>
                    <option value="opened">Opened</option>
                    <option value="denied">Denied</option>
                    <option value="open_failed">Open Failed</option>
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
                    href="/lpr"
                    class="rounded-lg border px-3 py-2 text-sm text-slate-600 hover:bg-slate-50 transition-colors"
                    title="Clear"
                >
                    <i class="ri-close-line"></i>
                </a>
            </div>
        </div>
    </form>

    <div class="bg-white rounded-xl border shadow-sm overflow-hidden">
        <div class="overflow-x-auto">
            <table class="w-full text-sm">
                <thead>
                    <tr
                        class="border-b bg-slate-50 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide"
                    >
                        <th class="px-4 py-3">Time</th>
                        <th class="px-4 py-3">Plate</th>
                        <th class="px-4 py-3">Outcome</th>
                        <th class="px-4 py-3">Reason</th>
                        <th class="px-4 py-3">Gate</th>
                        <th class="px-4 py-3">Event ID</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                    {#each data.records as r}
                        <tr class="hover:bg-slate-50 transition-colors">
                            <td
                                class="px-4 py-3 whitespace-nowrap text-slate-600"
                                >{fmtDate((r as any).occurredAt)}</td
                            >
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-700"
                                >{(r as any).plate || "—"}</td
                            >
                            <td class="px-4 py-3">
                                <span
                                    class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {outcomeBadge(
                                        (r as any).outcome,
                                    )}"
                                >
                                    {(r as any).outcome}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-slate-700"
                                >{(r as any).reason}</td
                            >
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-500"
                                title={(r as any).entityID}
                                >{short((r as any).entityID)}</td
                            >
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-500"
                                title={(r as any).eventID}
                                >{short((r as any).eventID)}</td
                            >
                        </tr>
                    {:else}
                        <tr>
                            <td
                                colspan="6"
                                class="px-4 py-12 text-center text-slate-400"
                            >
                                <i class="ri-radar-line text-2xl block mb-2"
                                ></i>
                                No LPR events found for the current filter
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    </div>
</div>
