import { IHappeningAdjustment } from '@sneat/extension-calendarius-contract';
import { describe, expect, it } from 'vitest';
import {
  applyOccurrenceAdjustments,
  happeningOccurrences,
  parseLocalDate,
  slotOccurrenceDates,
  windowDateRange,
} from './happening-occurrences';

describe('happening occurrences', () => {
  it('keeps two slots on the same day distinct', () => {
    const occurrences = happeningOccurrences(
      'lesson',
      {
        morning: {
          repeats: 'weekly',
          weekdays: ['mo'],
          start: { date: '2026-09-01', time: '09:00' },
        },
        evening: {
          repeats: 'weekly',
          weekdays: ['mo'],
          start: { date: '2026-09-01', time: '18:00' },
        },
      },
      new Date(2026, 8, 7),
      new Date(2026, 8, 7),
    );
    expect(occurrences.map((occurrence) => occurrence.id)).toEqual([
      'lesson:evening:2026-09-07',
      'lesson:morning:2026-09-07',
    ]);
  });

  it('preserves scheduled identity when one slot is canceled and another moves', () => {
    const base = happeningOccurrences(
      'lesson',
      {
        a: { repeats: 'once', start: { date: '2026-09-07' } },
        b: { repeats: 'once', start: { date: '2026-09-07' } },
      },
      new Date(2026, 8, 1),
      new Date(2026, 8, 30),
    );
    const adjustments: Record<string, IHappeningAdjustment> = {
      lesson: {
        slots: {
          a: { canceled: { at: '2026-09-01T00:00:00Z', by: { uid: 'u1' } } },
          b: {
            adjustment: {
              repeats: 'once',
              start: { date: '2026-09-09' },
            },
          },
        },
      },
    };
    const result = applyOccurrenceAdjustments(
      base,
      new Map([['2026-09-07', adjustments]]),
    );
    expect(result).toHaveLength(2);
    expect(result.find((v) => v.slotID === 'a')).toMatchObject({
      id: 'lesson:a:2026-09-07',
      canceled: true,
      effectiveDateISO: '2026-09-07',
    });
    expect(result.find((v) => v.slotID === 'b')).toMatchObject({
      id: 'lesson:b:2026-09-07',
      adjusted: true,
      effectiveDateISO: '2026-09-09',
    });
  });

  it('uses persisted start-date anchors for monthly and yearly slots', () => {
    expect(
      slotOccurrenceDates(
        { repeats: 'monthly', start: { date: '2026-01-31' } },
        new Date(2026, 0, 1),
        new Date(2026, 2, 31),
      ),
    ).toEqual(['2026-01-31', '2026-03-31']);
    expect(
      slotOccurrenceDates(
        { repeats: 'yearly', start: { date: '2024-02-29' } },
        new Date(2025, 0, 1),
        new Date(2028, 11, 31),
      ),
    ).toEqual(['2028-02-29']);
  });

  it('returns no guessed dates for unsupported cadences', () => {
    expect(
      slotOccurrenceDates(
        { repeats: 'UNKNOWN', start: { date: '2026-01-01' } },
        new Date(2026, 0, 1),
        new Date(2026, 11, 31),
      ),
    ).toEqual([]);
    expect(
      slotOccurrenceDates(
        { repeats: 'fortnightly', weekdays: ['tu'] },
        new Date(2026, 8, 1),
        new Date(2026, 8, 30),
      ),
    ).toEqual([]);
  });

  it('rejects rolled calendar dates and invalid or unbounded windows', () => {
    expect(parseLocalDate('2026-02-31')).toBeUndefined();
    expect(parseLocalDate('2026-13-01')).toBeUndefined();
    expect(
      windowDateRange({ fromMonthISO: '2026-13', months: 1 }),
    ).toBeUndefined();
    expect(
      windowDateRange({ fromMonthISO: '2026-01', months: Infinity }),
    ).toBeUndefined();
    expect(
      windowDateRange({ fromMonthISO: '2026-01', months: 121 }),
    ).toBeUndefined();
  });
});
