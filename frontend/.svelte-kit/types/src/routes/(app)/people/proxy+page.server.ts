// @ts-nocheck
import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { AUTH_COOKIE, authApi } from '$lib/api';
import { roleFromJWT } from '$lib/roles';

export const load = async ({ parent, url }: Parameters<PageServerLoad>[0]) => {
    const { token, role } = await parent();
    if (role !== 'admin' && role !== 'site_manager') {
        throw redirect(302, '/sessions');
    }

    const filterName = url.searchParams.get('name') ?? '';
    const filterPlate = url.searchParams.get('license_plate') ?? '';
    const filterSite = url.searchParams.get('site_id') ?? '';
    const filterStatus = url.searchParams.get('status') ?? '';
    const filterFrom = url.searchParams.get('from') ?? '';
    const filterTo = url.searchParams.get('to') ?? '';

    const params = new URLSearchParams();
    if (filterName) params.set('name', filterName);
    if (filterPlate) params.set('license_plate', filterPlate);
    if (filterSite) params.set('site_id', filterSite);
    if (filterStatus) params.set('status', filterStatus);
    if (filterFrom) params.set('from', new Date(`${filterFrom}T00:00:00Z`).toISOString());
    if (filterTo) params.set('until', new Date(`${filterTo}T23:59:59Z`).toISOString());

    const query = params.toString();
    const path = query ? `/api/v1/people?${query}` : '/api/v1/people';

    const res = await authApi(token, path);
    const people: Record<string, unknown>[] = res.ok ? await res.json() : [];

    return {
        role,
        people,
        filters: {
            name: filterName,
            license_plate: filterPlate,
            site_id: filterSite,
            status: filterStatus,
            from: filterFrom,
            to: filterTo
        }
    };
};

export const actions = {
    createUserWithVehicle: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });
        if (roleFromJWT(token) !== 'admin') return fail(403, { error: 'Only admins can create users' });

        const fd = await request.formData();
        const name = String(fd.get('name') ?? '').trim();
        const email = String(fd.get('email') ?? '').trim().toLowerCase();
        const password = String(fd.get('password') ?? '');
        const role = String(fd.get('role') ?? 'user').trim();
        const licensePlate = String(fd.get('license_plate') ?? '').trim().toUpperCase();

        if (!name || !email || !password || !role) {
            return fail(400, { error: 'Name, email, password and role are required' });
        }

        const createUserRes = await authApi(token, '/api/v1/auth/users', {
            method: 'POST',
            body: JSON.stringify({ name, email, password, role })
        });
        const createUserBody = await createUserRes.json().catch(() => ({}));
        if (!createUserRes.ok) {
            return fail(createUserRes.status, { error: (createUserBody as any).error ?? 'Failed to create user' });
        }

        const userID = String((createUserBody as any).ID ?? '');
        if (licensePlate && userID) {
            const createVehicleRes = await authApi(token, `/api/v1/people/users/${userID}/vehicles`, {
                method: 'POST',
                body: JSON.stringify({ license_plate: licensePlate })
            });
            const createVehicleBody = await createVehicleRes.json().catch(() => ({}));
            if (!createVehicleRes.ok) {
                return fail(createVehicleRes.status, {
                    error: (createVehicleBody as any).error ?? 'User created, but vehicle creation failed'
                });
            }
        }

        return {
            ok: true,
            action: 'createUserWithVehicle',
            message: licensePlate
                ? `Created user ${email} with plate ${licensePlate}`
                : `Created user ${email}`,
            created_user_id: userID
        };
    },

    addVehicleToUser: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });

        const role = roleFromJWT(token);
        if (role !== 'admin' && role !== 'site_manager' && role !== 'user') {
            return fail(403, { error: 'Forbidden' });
        }

        const fd = await request.formData();
        const userID = String(fd.get('user_id') ?? '').trim();
        const licensePlate = String(fd.get('license_plate') ?? '').trim().toUpperCase();

        if (!userID || !licensePlate) {
            return fail(400, { error: 'User ID and license plate are required' });
        }

        const res = await authApi(token, `/api/v1/people/users/${userID}/vehicles`, {
            method: 'POST',
            body: JSON.stringify({ license_plate: licensePlate })
        });
        const body = await res.json().catch(() => ({}));
        if (!res.ok) return fail(res.status, { error: (body as any).error ?? 'Failed to add vehicle' });

        return {
            ok: true,
            action: 'addVehicleToUser',
            message: `Added plate ${licensePlate} to user ${userID}`
        };
    },

    updateVehiclePlate: async ({ request, cookies }: import('./$types').RequestEvent) => {
        const token = cookies.get(AUTH_COOKIE);
        if (!token) return fail(401, { error: 'Not authenticated' });

        const role = roleFromJWT(token);
        if (role !== 'admin' && role !== 'site_manager' && role !== 'user') {
            return fail(403, { error: 'Forbidden' });
        }

        const fd = await request.formData();
        const vehicleID = String(fd.get('vehicle_id') ?? '').trim();
        const licensePlate = String(fd.get('license_plate') ?? '').trim().toUpperCase();

        if (!vehicleID || !licensePlate) {
            return fail(400, { error: 'Vehicle ID and license plate are required' });
        }

        const res = await authApi(token, `/api/v1/people/vehicles/${vehicleID}/license-plate`, {
            method: 'PATCH',
            body: JSON.stringify({ license_plate: licensePlate })
        });
        const body = await res.json().catch(() => ({}));
        if (!res.ok) return fail(res.status, { error: (body as any).error ?? 'Failed to update vehicle plate' });

        return {
            ok: true,
            action: 'updateVehiclePlate',
            message: `Updated plate for vehicle ${vehicleID}`
        };
    }
};
;null as any as Actions;