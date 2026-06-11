export function fmtDate(iso: string | null | undefined): string {
    if (!iso) return '—';
    if (iso.startsWith('0001-01-01')) return '—';
    return new Date(iso).toLocaleString('en-GB', {
        day: '2-digit', month: 'short', year: 'numeric',
        hour: '2-digit', minute: '2-digit'
    });
}

export function fmtDateOnly(iso: string | null | undefined): string {
    if (!iso) return '—';
    return new Date(iso).toLocaleDateString('en-GB', {
        day: '2-digit', month: 'short', year: 'numeric'
    });
}

export function short(id: string | null | undefined): string {
    if (!id) return '—';
    return id.slice(0, 8) + '…';
}

export type VehicleDisplay = {
    title: string;
    primary: string;
    secondary: string;
};

export function vehicleDisplay(
    role: string,
    vehicleID: string | null | undefined,
    licensePlate: string | null | undefined,
): VehicleDisplay {
    const plate = licensePlate?.trim() || '—';
    const id = vehicleID?.trim() || '—';

    if (role === 'admin') {
        return {
            title: vehicleID || licensePlate || '—',
            primary: short(vehicleID),
            secondary: plate,
        };
    }

    return {
        title: licensePlate || vehicleID || '—',
        primary: plate,
        secondary: '',
    };
}

export function duration(from: string, to: string | null | undefined): string {
    if (!to) return 'ongoing';
    const ms = new Date(to).getTime() - new Date(from).getTime();
    const h = Math.floor(ms / 3600000);
    const m = Math.floor((ms % 3600000) / 60000);
    return h > 0 ? `${h}h ${m}m` : `${m}m`;
}

export function statusBadge(status: string): string {
    const map: Record<string, string> = {
        active: 'bg-green-100 text-green-800',
        completed: 'bg-slate-100 text-slate-600',
        confirmed: 'bg-blue-100 text-blue-800',
        cancelled: 'bg-red-100 text-red-700',
        no_show: 'bg-orange-100 text-orange-700',
        pending: 'bg-yellow-100 text-yellow-800',
        accepted: 'bg-green-100 text-green-800',
        expired: 'bg-slate-100 text-slate-500',
        revoked: 'bg-red-100 text-red-700',
        online: 'bg-green-100 text-green-800',
        offline: 'bg-red-100 text-red-700',
        unknown: 'bg-slate-100 text-slate-500',
        lpr: 'bg-cyan-100 text-cyan-800',
        manual: 'bg-purple-100 text-purple-800',
        booking: 'bg-indigo-100 text-indigo-800',
    };
    return map[status] ?? 'bg-slate-100 text-slate-700';
}

export function siteName(sites: { ID: string; Name: string }[], id: string | null | undefined): string {
    if (!id) return '—';
    return sites.find(s => s.ID === id)?.Name ?? short(id);
}

type CsvValue = string | number | boolean | null | undefined;

function csvCell(value: CsvValue): string {
    const normalized = value == null ? '' : String(value);
    const escaped = normalized.replace(/"/g, '""');
    return `"${escaped}"`;
}

export function downloadCsv(filename: string, headers: string[], rows: CsvValue[][]): void {
    const headerLine = headers.map(csvCell).join(',');
    const rowLines = rows.map((row) => row.map(csvCell).join(','));
    const csv = [headerLine, ...rowLines].join('\n');

    const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
}

function slugifyFilenamePart(value: string): string {
    return value
        .toLowerCase()
        .trim()
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, '')
        .slice(0, 24);
}

export function buildCsvFilename(
    base: string,
    filters: Record<string, string | number | boolean | null | undefined>,
): string {
    const parts: string[] = [];
    for (const [key, rawValue] of Object.entries(filters)) {
        if (rawValue == null) continue;
        const value = String(rawValue).trim();
        if (!value) continue;
        const keySlug = slugifyFilenamePart(key);
        const valueSlug = slugifyFilenamePart(value);
        if (!keySlug || !valueSlug) continue;
        parts.push(`${keySlug}-${valueSlug}`);
    }

    const date = new Date().toISOString().slice(0, 10);
    const baseSlug = slugifyFilenamePart(base) || 'export';
    const filterSuffix = parts.length ? `-${parts.join('-')}` : '';
    return `${baseSlug}${filterSuffix}-${date}.csv`;
}
