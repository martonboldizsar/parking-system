<script lang="ts">
    import {
        fmtDate,
        short,
        statusBadge,
        siteName,
        vehicleDisplay,
    } from "$lib/utils";

    let { data } = $props();

    const activeSessions = $derived(
        data.sessions.filter((s: any) => s.Status === "active").length,
    );
    const totalSessions = $derived(data.sessions.length);
    const pendingInvites = $derived(
        data.invitations.filter((i: any) => i.Status === "pending").length,
    );
    const confirmedBkg = $derived(
        data.bookings.filter((b: any) => b.Status === "confirmed").length,
    );
    const totalSites = $derived(data.sites.length);

    const recentSessions = $derived([...data.sessions].slice(0, 8));
    const recentInvitations = $derived([...data.invitations].slice(0, 6));
    const recentAudit = $derived([...data.audit].slice(0, 8));

    const stats = $derived([
        {
            label: "Active Sessions",
            value: activeSessions,
            icon: "ri-car-line",
            color: "bg-green-500",
        },
        {
            label: "Confirmed Bookings",
            value: confirmedBkg,
            icon: "ri-calendar-check-line",
            color: "bg-blue-500",
        },
        {
            label: "Pending Invitations",
            value: pendingInvites,
            icon: "ri-mail-send-line",
            color: "bg-yellow-500",
        },
        {
            label: "Sites",
            value: totalSites,
            icon: "ri-map-pin-line",
            color: "bg-cyan-500",
        },
    ]);
</script>

<svelte:head><title>Dashboard — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-6">
    <!-- Header -->
    <div class="flex items-center justify-between">
        <div>
            <h1 class="text-xl font-semibold text-slate-900">Dashboard</h1>
            <p class="text-sm text-slate-500 mt-0.5">
                API:
                <span class="inline-flex items-center gap-1">
                    <span
                        class="w-2 h-2 rounded-full {data.health?.status ===
                        'ok'
                            ? 'bg-green-500'
                            : 'bg-red-500'}"
                    ></span>
                    {data.health?.status ?? "unknown"}
                </span>
            </p>
        </div>
    </div>

    <!-- Stat cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {#each stats as s}
            <div class="bg-white rounded-xl border p-5 shadow-sm">
                <div class="flex items-center justify-between">
                    <span class="text-sm text-slate-500">{s.label}</span>
                    <span
                        class="w-9 h-9 rounded-lg {s.color} flex items-center justify-center"
                    >
                        <i class="{s.icon} text-white text-lg"></i>
                    </span>
                </div>
                <p class="mt-3 text-3xl font-bold text-slate-900">{s.value}</p>
            </div>
        {/each}
    </div>

    <!-- Two-column content -->
    <div class="grid lg:grid-cols-2 gap-6">
        <!-- Recent sessions -->
        <div class="bg-white rounded-xl border shadow-sm">
            <div class="px-5 py-4 border-b flex items-center justify-between">
                <h2 class="font-semibold text-slate-800">Recent Sessions</h2>
                <a
                    href="/sessions"
                    class="text-xs text-cyan-600 hover:underline">View all →</a
                >
            </div>
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead>
                        <tr
                            class="border-b bg-slate-50 text-left text-xs text-slate-500 uppercase tracking-wide"
                        >
                            <th class="px-4 py-2">Session ID</th>
                            <th class="px-4 py-2">Vehicle</th>
                            <th class="px-4 py-2">Site</th>
                            <th class="px-4 py-2">Entry</th>
                            <th class="px-4 py-2">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each recentSessions as s}
                            <tr
                                class="border-b last:border-0 hover:bg-slate-50"
                            >
                                <td
                                    class="px-4 py-2.5 font-mono text-xs text-slate-500"
                                    >{short((s as any).ID)}</td
                                >
                                <td
                                    class="px-4 py-2.5 font-mono text-xs text-slate-500"
                                >
                                    <div>
                                        {vehicleDisplay(
                                            "admin",
                                            (s as any).VehicleID,
                                            (s as any).LicensePlate,
                                        ).primary}
                                    </div>
                                    <div
                                        class="text-[11px] text-slate-600 font-semibold"
                                    >
                                        {vehicleDisplay(
                                            "admin",
                                            (s as any).VehicleID,
                                            (s as any).LicensePlate,
                                        ).secondary}
                                    </div>
                                </td>
                                <td class="px-4 py-2.5 text-slate-700"
                                    >{siteName(
                                        data.sites,
                                        (s as any).SiteID,
                                    )}</td
                                >
                                <td class="px-4 py-2.5 text-slate-600"
                                    >{fmtDate((s as any).EntryAt)}</td
                                >
                                <td class="px-4 py-2.5">
                                    <span
                                        class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                            (s as any).Status,
                                        )}"
                                    >
                                        {(s as any).Status}
                                    </span>
                                </td>
                            </tr>
                        {:else}
                            <tr
                                ><td
                                    colspan="5"
                                    class="px-4 py-6 text-center text-slate-400 text-sm"
                                    >No sessions yet</td
                                ></tr
                            >
                        {/each}
                    </tbody>
                </table>
            </div>
        </div>

        <!-- Recent invitations -->
        <div class="bg-white rounded-xl border shadow-sm">
            <div class="px-5 py-4 border-b flex items-center justify-between">
                <h2 class="font-semibold text-slate-800">Recent Invitations</h2>
                <a
                    href="/invitations"
                    class="text-xs text-cyan-600 hover:underline">View all →</a
                >
            </div>
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead>
                        <tr
                            class="border-b bg-slate-50 text-left text-xs text-slate-500 uppercase tracking-wide"
                        >
                            <th class="px-4 py-2">Plate</th>
                            <th class="px-4 py-2">Site</th>
                            <th class="px-4 py-2">Valid Until</th>
                            <th class="px-4 py-2">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each recentInvitations as inv}
                            <tr
                                class="border-b last:border-0 hover:bg-slate-50"
                            >
                                <td class="px-4 py-2.5 font-mono text-xs"
                                    >{(inv as any).LicensePlate}</td
                                >
                                <td class="px-4 py-2.5 text-slate-700"
                                    >{siteName(
                                        data.sites,
                                        (inv as any).SiteID,
                                    )}</td
                                >
                                <td class="px-4 py-2.5 text-slate-600"
                                    >{fmtDate((inv as any).ValidUntil)}</td
                                >
                                <td class="px-4 py-2.5">
                                    <span
                                        class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(
                                            (inv as any).Status,
                                        )}"
                                    >
                                        {(inv as any).Status}
                                    </span>
                                </td>
                            </tr>
                        {:else}
                            <tr
                                ><td
                                    colspan="4"
                                    class="px-4 py-6 text-center text-slate-400 text-sm"
                                    >No invitations yet</td
                                ></tr
                            >
                        {/each}
                    </tbody>
                </table>
            </div>
        </div>
    </div>

    <!-- Recent audit events -->
    <div class="bg-white rounded-xl border shadow-sm">
        <div class="px-5 py-4 border-b flex items-center justify-between">
            <h2 class="font-semibold text-slate-800">Recent Audit Events</h2>
            <a href="/audit" class="text-xs text-cyan-600 hover:underline"
                >View all →</a
            >
        </div>
        <div class="overflow-x-auto">
            <table class="w-full text-sm">
                <thead>
                    <tr
                        class="border-b bg-slate-50 text-left text-xs text-slate-500 uppercase tracking-wide"
                    >
                        <th class="px-4 py-2">Time</th>
                        <th class="px-4 py-2">Entity</th>
                        <th class="px-4 py-2">Event</th>
                        <th class="px-4 py-2">Source</th>
                    </tr>
                </thead>
                <tbody>
                    {#each recentAudit as ev}
                        <tr class="border-b last:border-0 hover:bg-slate-50">
                            <td
                                class="px-4 py-2.5 text-slate-500 whitespace-nowrap"
                                >{fmtDate((ev as any).OccurredAt)}</td
                            >
                            <td class="px-4 py-2.5">
                                <span
                                    class="inline-flex px-2 py-0.5 rounded text-xs bg-slate-100 text-slate-600"
                                    >{(ev as any).EntityType}</span
                                >
                            </td>
                            <td class="px-4 py-2.5 text-slate-700"
                                >{(ev as any).EventType}</td
                            >
                            <td class="px-4 py-2.5 text-slate-500 text-xs"
                                >{(ev as any).SourceSystem ?? "—"}</td
                            >
                        </tr>
                    {:else}
                        <tr
                            ><td
                                colspan="4"
                                class="px-4 py-6 text-center text-slate-400 text-sm"
                                >No audit events yet</td
                            ></tr
                        >
                    {/each}
                </tbody>
            </table>
        </div>
    </div>
</div>
