<script lang="ts">
    let { data } = $props();
    const sites = $derived((data.sites ?? []) as any[]);
</script>

<svelte:head><title>My Sites — ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-5">
    <div>
        <h1 class="text-xl font-semibold text-slate-900">My Sites</h1>
        <p class="text-sm text-slate-500 mt-0.5">
            Parking sites you are authorized to use
        </p>
    </div>

    {#if sites.length === 0}
        <div
            class="bg-white rounded-xl border border-slate-200 p-10 text-center text-slate-400"
        >
            <i class="ri-map-pin-line text-3xl mb-2 block"></i>
            <p class="text-sm">You have no authorized sites yet.</p>
        </div>
    {:else}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {#each sites as site}
                <div
                    class="bg-white rounded-xl border border-slate-200 p-5 space-y-2"
                >
                    <div class="flex items-start justify-between gap-2">
                        <div class="flex items-center gap-2 min-w-0">
                            <i
                                class="ri-map-pin-2-fill text-cyan-500 text-lg flex-shrink-0"
                            ></i>
                            <h2 class="font-semibold text-slate-800 truncate">
                                {site.Name}
                            </h2>
                        </div>
                        <span
                            class="text-xs bg-cyan-50 text-cyan-700 border border-cyan-200 rounded-full px-2.5 py-0.5 whitespace-nowrap"
                        >
                            {site.TotalSlots ?? 0} slots
                        </span>
                    </div>
                    {#if site.Description}
                        <p class="text-sm text-slate-500 line-clamp-2">
                            {site.Description}
                        </p>
                    {/if}
                </div>
            {/each}
        </div>
    {/if}
</div>
