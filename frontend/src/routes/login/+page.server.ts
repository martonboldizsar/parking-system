import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api, AUTH_COOKIE } from '$lib/api';

export const load: PageServerLoad = ({ cookies }) => {
    if (cookies.get(AUTH_COOKIE)) {
        throw redirect(302, '/dashboard');
    }
    return {};
};

export const actions: Actions = {
    default: async ({ request, cookies }) => {
        const fd = await request.formData();
        const email = String(fd.get('email') ?? '');
        const password = String(fd.get('password') ?? '');

        if (!email || !password) {
            return fail(400, { error: 'Email and password are required' });
        }

        const res = await api('/api/v1/auth/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email, password })
        });
        const body = await res.json();

        if (!res.ok || !body.token) {
            return fail(401, { error: body.error ?? 'Invalid credentials' });
        }

        cookies.set(AUTH_COOKIE, body.token, {
            httpOnly: true,
            sameSite: 'lax',
            path: '/',
            maxAge: 60 * 60 * 24
        });

        throw redirect(302, '/dashboard');
    }
};
