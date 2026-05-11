<svelte:head><title>Visitor Access - ParkingOS</title></svelte:head>

<div class="p-6 md:p-8 space-y-6">
    <div>
        <h1 class="text-2xl font-semibold text-slate-900">Visitor Access</h1>
        <p class="mt-1 text-sm text-slate-600">
            You are signed in as a visitor. Use invitations to access parking.
        </p>
    </div>

    <div class="grid gap-4 md:grid-cols-1">
        <a
            href="/invitations"
            class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm transition hover:border-cyan-300 hover:shadow"
        >
            <div class="flex items-center gap-3">
                <span
                    class="inline-flex h-10 w-10 items-center justify-center rounded-lg bg-cyan-100 text-cyan-700"
                >
                    <i class="ri-mail-open-line text-lg"></i>
                </span>
                <div>
                    <h2 class="text-base font-semibold text-slate-900">
                        Invitations
                    </h2>
                    <p class="text-sm text-slate-600">
                        Accept and track your invitation access.
                    </p>
                </div>
            </div>
        </a>
    </div>
</div>
