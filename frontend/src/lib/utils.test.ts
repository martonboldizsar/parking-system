import { describe, expect, it } from 'vitest';
import { duration, statusBadge } from './utils';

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
});
