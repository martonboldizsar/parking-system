export const API_BASE_URL = process.env.API_BASE_URL ?? 'http://localhost:8080';
export const AUTH_COOKIE = 'parking_token';

export async function api(path: string, init?: RequestInit) {
    return fetch(`${API_BASE_URL}${path}`, init);
}

export async function authApi(token: string, path: string, init?: RequestInit) {
    return api(path, {
        ...init,
        headers: {
            'Content-Type': 'application/json',
            Authorization: `Bearer ${token}`,
            ...(init?.headers ?? {})
        }
    });
}
