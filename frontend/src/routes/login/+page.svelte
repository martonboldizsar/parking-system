<script lang="ts">
    let { form } = $props();

    let email = $state("admin@example.com");
    let password = $state("");
</script>

<svelte:head><title>Sign in — ParkingOS</title></svelte:head>

<div class="min-h-screen flex items-center justify-center bg-slate-100 px-4">
    <div class="w-full max-w-sm">
        <div class="mb-8 text-center">
            <i class="ri-parking-box-fill text-5xl text-cyan-600"></i>
            <h1 class="mt-3 text-2xl font-semibold text-slate-900">
                ParkingOS
            </h1>
            <p class="mt-1 text-sm text-slate-500">
                Sign in to the admin console
            </p>
        </div>

        <form
            method="POST"
            class="bg-white rounded-2xl shadow-sm border p-8 space-y-4"
        >
            {#if form?.error}
                <div
                    class="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"
                >
                    <i class="ri-error-warning-line mr-1"></i>{form.error}
                </div>
            {/if}

            <div>
                <label
                    for="login-email"
                    class="block text-sm font-medium text-slate-700 mb-1"
                    >Email</label
                >
                <input
                    id="login-email"
                    name="email"
                    type="email"
                    bind:value={email}
                    required
                    autocomplete="email"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <div>
                <label
                    for="login-password"
                    class="block text-sm font-medium text-slate-700 mb-1"
                    >Password</label
                >
                <input
                    id="login-password"
                    name="password"
                    type="password"
                    bind:value={password}
                    required
                    autocomplete="current-password"
                    class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-cyan-500"
                />
            </div>

            <button
                type="submit"
                class="w-full rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-medium text-white hover:bg-slate-800 transition-colors"
            >
                Sign in
            </button>
        </form>

        <p class="mt-4 text-center text-xs text-slate-400">
            Default: admin@example.com · run <code
                class="font-mono bg-slate-200 px-1 rounded">make seed</code
            > to create admin user
        </p>
    </div>
</div>
