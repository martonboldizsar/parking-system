export function roleFromJWT(token: string): string {
    const parts = token.split('.');
    if (parts.length < 2) return '';
    try {
        const payload = parts[1].replace(/-/g, '+').replace(/_/g, '/');
        const json = Buffer.from(payload, 'base64').toString('utf8');
        const claims = JSON.parse(json) as { role?: string };
        return claims.role ?? '';
    } catch {
        return '';
    }
}
