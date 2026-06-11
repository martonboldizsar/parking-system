<script lang="ts">
    import { page } from "$app/state";

    let { data, children } = $props();

    const role = $derived((data as any).role ?? "");
    const nav = $derived.by(() => {
        const items: { href: string; label: string; icon: string }[] = [];

        if (role === "admin") {
            items.push({
                href: "/dashboard",
                label: "Dashboard",
                icon: "ri-dashboard-line",
            });
        }

        if (role !== "visitor") {
            items.push({
                href: "/sessions",
                label: "Sessions",
                icon: "ri-car-line",
            });
            items.push({
                href: "/bookings",
                label: "Bookings",
                icon: "ri-calendar-check-line",
            });
        }

        if (
            role === "admin" ||
            role === "site_manager" ||
            role === "operator"
        ) {
            items.push({
                href: "/sites",
                label: "Sites & Gates",
                icon: "ri-map-pin-line",
            });
        }

        if (role === "admin" || role === "site_manager") {
            items.push({
                href: "/people",
                label: "Users & Visitors",
                icon: "ri-team-line",
            });
        }

        if (role === "user") {
            items.push({
                href: "/mysites",
                label: "My Sites",
                icon: "ri-map-pin-line",
            });
        }

        items.push({
            href: "/invitations",
            label: "Invitations",
            icon: "ri-mail-send-line",
        });

        if (role === "admin") {
            items.push({
                href: "/audit",
                label: "Audit Log",
                icon: "ri-history-line",
            });
            items.push({
                href: "/lpr",
                label: "LPR Monitor",
                icon: "ri-radar-line",
            });
        }

        return items;
    });

    let menuOpen = $state(false);

    function isActive(href: string) {
        return (
            page.url.pathname === href ||
            page.url.pathname.startsWith(href + "/")
        );
    }
</script>

<div class="flex h-screen bg-slate-100 overflow-hidden">
    <!-- Desktop sidebar -->
    <aside
        class="hidden lg:flex w-56 flex-col flex-shrink-0 bg-slate-900 text-white"
    >
        <div class="px-5 py-5 border-b border-slate-700/60">
            <div class="flex items-center gap-2.5">
                <i
                    class="ri-parking-box-fill text-cyan-400 text-2xl leading-none"
                ></i>
                <span class="font-semibold text-lg tracking-tight"
                    >ParkingOS</span
                >
            </div>
        </div>

        <nav class="flex-1 px-3 py-4 space-y-0.5 overflow-y-auto">
            {#each nav as item}
                <a
                    href={item.href}
                    class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors
                           {isActive(item.href)
                        ? 'bg-cyan-600 text-white'
                        : 'text-slate-400 hover:text-white hover:bg-slate-800'}"
                >
                    <i class="{item.icon} text-base w-4 text-center"></i>
                    {item.label}
                </a>
            {/each}
        </nav>

        <div class="px-3 py-4 border-t border-slate-700/60">
            <form method="POST" action="/logout">
                <button
                    type="submit"
                    class="flex items-center gap-3 px-3 py-2 w-full rounded-lg text-sm text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
                >
                    <i class="ri-logout-box-r-line text-base w-4 text-center"
                    ></i>
                    Sign out
                </button>
            </form>
        </div>
    </aside>

    <!-- Mobile layout -->
    <div class="flex flex-col flex-1 min-w-0">
        <!-- Mobile top bar -->
        <header
            class="lg:hidden flex items-center justify-between bg-slate-900 text-white px-4 py-3 flex-shrink-0"
        >
            <div class="flex items-center gap-2">
                <i class="ri-parking-box-fill text-cyan-400 text-xl"></i>
                <span class="font-semibold">ParkingOS</span>
            </div>
            <button
                aria-label="Toggle navigation menu"
                onclick={() => (menuOpen = !menuOpen)}
                class="text-xl p-1"
            >
                <i class={menuOpen ? "ri-close-line" : "ri-menu-line"}></i>
            </button>
        </header>

        <!-- Mobile menu -->
        {#if menuOpen}
            <div
                class="lg:hidden bg-slate-800 text-white px-3 py-3 space-y-0.5 flex-shrink-0 shadow-lg z-10"
            >
                {#each nav as item}
                    <a
                        href={item.href}
                        onclick={() => (menuOpen = false)}
                        class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium
                               {isActive(item.href)
                            ? 'bg-cyan-600 text-white'
                            : 'text-slate-400 hover:text-white hover:bg-slate-800'}"
                    >
                        <i class="{item.icon} text-base w-4 text-center"></i>
                        {item.label}
                    </a>
                {/each}
                <div class="pt-2 border-t border-slate-700/60">
                    <form method="POST" action="/logout">
                        <button
                            type="submit"
                            class="flex items-center gap-3 px-3 py-2 text-sm text-slate-400 w-full"
                        >
                            <i class="ri-logout-box-r-line w-4 text-center"></i>
                            Sign out
                        </button>
                    </form>
                </div>
            </div>
        {/if}

        <!-- Page content -->
        <main class="flex-1 overflow-y-auto">
            {@render children()}
        </main>
    </div>
</div>
