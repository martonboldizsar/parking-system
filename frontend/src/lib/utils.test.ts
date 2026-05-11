import { describe, expect, it } from 'vitest';
import { duration, fmtDateOnly, short, siteName, statusBadge, vehicleDisplay } from './utils';

describe('utils', () => {
    it('duration returns ongoing when end is missing', () => {
        expect(duration('2026-05-11T10:00:00Z', null)).toBe('ongoing');
    });

    it('duration formats hours and minutes', () => {
        expect(duration('2026-05-11T10:00:00Z', '2026-05-11T12:30:00Z')).toBe('2h 30m');
    });

    it('statusBadge returns mapped class for known values', () => {
        expect(statusBadge('active')).toContain('bg-green-100');
    });

    it('statusBadge returns default class for unknown values', () => {
        expect(statusBadge('something_new')).toBe('bg-slate-100 text-slate-700');
    });

    it('vehicleDisplay shows id and plate for admin', () => {
        expect(vehicleDisplay('admin', 'veh-123456', 'ABC-123')).toEqual({
            title: 'veh-123456',
            primary: 'veh-1234…',
            secondary: 'ABC-123',
        });
    });

    it('vehicleDisplay shows plate only for non-admin roles', () => {
        expect(vehicleDisplay('user', 'veh-123456', 'ABC-123')).toEqual({
            title: 'ABC-123',
            primary: 'ABC-123',
            secondary: '',
        });
        expect(vehicleDisplay('operator', 'veh-123456', 'ABC-123')).toEqual({
            title: 'ABC-123',
            primary: 'ABC-123',
            secondary: '',
        });
        expect(vehicleDisplay('site_manager', 'veh-123456', 'ABC-123')).toEqual({
            title: 'ABC-123',
            primary: 'ABC-123',
            secondary: '',
        });
        expect(vehicleDisplay('visitor', 'veh-123456', 'ABC-123')).toEqual({
            title: 'ABC-123',
            primary: 'ABC-123',
            secondary: '',
        });
    });

    it('vehicleDisplay falls back gracefully when data is missing', () => {
        expect(vehicleDisplay('admin', null, null)).toEqual({
            title: '—',
            primary: '—',
            secondary: '—',
        });
        expect(vehicleDisplay('user', null, '')).toEqual({
            title: '—',
            primary: '—',
            secondary: '',
        });
    });

    it('vehicleDisplay uses plate in admin title fallback when id is missing', () => {
        expect(vehicleDisplay('admin', '', 'ZZZ-999').title).toBe('ZZZ-999');
    });

    it('short returns placeholder for empty ids', () => {
        expect(short('')).toBe('—');
        expect(short(null)).toBe('—');
    });

    it('siteName returns mapped name and falls back to short id', () => {
        const sites = [{ ID: 'site-123456789', Name: 'Downtown Parking' }];
        expect(siteName(sites, 'site-123456789')).toBe('Downtown Parking');
        expect(siteName(sites, 'site-abcdefghi')).toBe('site-abc…');
        expect(siteName(sites, '')).toBe('—');
    });

    it('fmtDateOnly returns placeholder for missing dates', () => {
        expect(fmtDateOnly(null)).toBe('—');
        expect(fmtDateOnly(undefined)).toBe('—');
    });
});
