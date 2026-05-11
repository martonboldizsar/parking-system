<script lang="ts">
    import { buildCsvFilename, downloadCsv, fmtDate, short } from "$lib/utils";

    let { data } = $props();

    let q = $state("");
    let entity = $state("");
    let event = $state("");

    $effect(() => {
        q = data.filters.q ?? "";
        entity = data.filters.entity ?? "";
        event = data.filters.event ?? "";
    });

    let expandedRow = $state<string | null>(null);

    function toggleRow(id: string) {
        expandedRow = expandedRow === id ? null : id;
    }

    const total = $derived(data.audit.length);

    function exportAuditCsv() {
        const rows = (data.audit as any[]).map((ev) => [
            ev.ID,
            ev.OccurredAt,
            ev.EntityType,
            ev.EntityID,
            ev.EventType,
            ev.ActorType,
            ev.ActorID ?? "",
            ev.SourceSystem ?? "",
            JSON.stringify(ev.Payload ?? {}),
        ]);
        const filename = buildCsvFilename("audit-log", {
            q,
            entity,
            event,
        });
        downloadCsv(
            filename,
            [
                "event_id",
                "occurred_at",
                "entity_type",
                "entity_id",
                "event_type",
                "actor_type",
                "actor_id",
                "source_system",
                "payload",
            ],
            rows,
        );
    }
</script>

<svelte:head><title>Audit Log — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">Audit Log</h1>
            <p class="text-sm text-slate-500 mt-0.5">
                {total} event{total !== 1 ? "s" : ""} (most recent 100)
            </p>
        </div>
        <button
            type="button"
            onclick={exportAuditCsv}
            disabled={data.audit.length === 0}
            class="rounded-lg border px-3 py-2 text-sm text-slate-700 hover:bg-slate-50 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
        >
            <i class="ri-file-download-line mr-1"></i>Export CSV
        </button>
    </div>

    <!-- Filters -->
    <form method="GET" class="bg-white rounded-xl border shadow-sm p-4">
        <div class="grid grid-cols-2 md:grid-cols-4 gap-3 items-end">
            <div class="col-span-2 md:col-span-1">
                <label
                    for="audit-search"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Search</label
                >
                <input
                    id="audit-search"
                    type="text"
                    name="q"
                    bind:value={q}
                    placeholder="Type, source…"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="audit-entity"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Entity type</label
                >
                <select
                    id="audit-entity"
                    name="entity"
                    bind:value={entity}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">All entities</option>
                    {#each data.entityTypes as et}
                        <option value={et}>{et}</option>
                    {/each}
                </select>
            </div>

            <div>
                <label
                    for="audit-event"
                    class="block text-xs font-medium text-slate-600 mb-1"
                    >Event type</label
                >
                <select
                    id="audit-event"
                    name="event"
                    bind:value={event}
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                >
                    <option value="">All events</option>
                    {#each data.eventTypes as ev}
                        <option value={ev}>{ev}</option>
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
                    href="/audit"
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
                        <th class="px-4 py-3">Time</th>
                        <th class="px-4 py-3">Entity</th>
                        <th class="px-4 py-3">Entity ID</th>
                        <th class="px-4 py-3">Event</th>
                        <th class="px-4 py-3">Actor</th>
                        <th class="px-4 py-3">Source</th>
                        <th class="px-4 py-3">Payload</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                    {#each data.audit as ev}
                        <tr class="hover:bg-slate-50 transition-colors">
                            <td
                                class="px-4 py-3 text-slate-500 whitespace-nowrap text-xs"
                                >{fmtDate((ev as any).OccurredAt)}</td
                            >
                            <td class="px-4 py-3">
                                <span
                                    class="inline-flex px-2 py-0.5 rounded text-xs bg-blue-50 text-blue-700 font-medium"
                                >
                                    {(ev as any).EntityType}
                                </span>
                            </td>
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-500"
                                title={(ev as any).EntityID}
                            >
                                {short((ev as any).EntityID)}
                            </td>
                            <td class="px-4 py-3 text-slate-700 font-medium"
                                >{(ev as any).EventType}</td
                            >
                            <td
                                class="px-4 py-3 font-mono text-xs text-slate-500"
                                title={(ev as any).ActorID ?? ""}
                            >
                                {#if (ev as any).ActorID}
                                    {short((ev as any).ActorID)}
                                {:else}
                                    <span class="text-slate-300">system</span>
                                {/if}
                            </td>
                            <td class="px-4 py-3 text-xs text-slate-500"
                                >{(ev as any).SourceSystem || "—"}</td
                            >
                            <td class="px-4 py-3">
                                {#if (ev as any).Payload && Object.keys((ev as any).Payload).length > 0}
                                    <button
                                        onclick={() =>
                                            toggleRow((ev as any).ID)}
                                        class="text-xs text-cyan-600 hover:underline"
                                    >
                                        {expandedRow === (ev as any).ID
                                            ? "Hide"
                                            : "View"}
                                    </button>
                                {:else}
                                    <span class="text-slate-300 text-xs">—</span
                                    >
                                {/if}
                            </td>
                        </tr>
                        {#if expandedRow === (ev as any).ID}
                            <tr class="bg-slate-50">
                                <td colspan="7" class="px-6 py-3">
                                    <pre
                                        class="text-xs text-slate-700 bg-slate-100 rounded-lg p-3 overflow-x-auto whitespace-pre-wrap">{JSON.stringify(
                                            (ev as any).Payload,
                                            null,
                                            2,
                                        )}</pre>
                                </td>
                            </tr>
                        {/if}
                    {:else}
                        <tr>
                            <td
                                colspan="7"
                                class="px-4 py-12 text-center text-slate-400"
                            >
                                <i class="ri-history-line text-2xl block mb-2"
                                ></i>
                                No audit events found
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
        {#if data.audit.length === 100}
            <div class="px-4 py-3 border-t bg-slate-50 text-xs text-slate-500">
                Showing most recent 100 events. Use filters to narrow results.
            </div>
        {/if}
    </div>
</div>
