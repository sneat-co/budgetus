import { describe, expect, it } from 'vitest';
import {
  budgetProjectionResolutionMessage,
  contactNames,
  resolvedLineItemIDs,
} from './budget-page.component';

describe('BudgetPage helpers', () => {
  it('names shared bill participants from Space contacts', () => {
    expect(
      contactNames([
        {
          id: 'alice',
          brief: {
            type: 'person',
            shortTitle: 'Alice',
            title: 'Alice Example',
          },
        },
        {
          id: 'bob',
          brief: { type: 'person', shortTitle: ' ', title: 'Bob Example' },
        },
      ]),
    ).toEqual({ alice: 'Alice', bob: 'Bob Example' });
  });

  it('keeps a stable identifier when a Space contact has no display title', () => {
    expect(
      contactNames([{ id: 'contact-1', brief: { type: 'person' } }]),
    ).toEqual({ 'contact-1': 'contact-1' });
  });
});

describe('budgetProjectionResolutionMessage', () => {
  it('explains that only an exact source match replaces expected cost', () => {
    expect(
      budgetProjectionResolutionMessage({
        state: 'matched',
        affectedLineItemIDs: ['calendar:utility:2026-09'],
        replacedExpectedAmount: { currency: 'EUR', value: 12000 },
      }),
    ).toContain('actual replaces that expectation');
  });

  it.each(['unmatched', 'ambiguous'] as const)(
    'does not claim replacement for an %s bill',
    (state) => {
      expect(budgetProjectionResolutionMessage({ state })).toContain(
        'No expectation was replaced',
      );
    },
  );
});

describe('resolvedLineItemIDs', () => {
  it('locks only lines replaced through an exact source match', () => {
    expect([
      ...resolvedLineItemIDs([
        {
          projectionResolution: {
            state: 'matched',
            affectedLineItemIDs: ['expected-september'],
          },
        },
        {
          projectionResolution: {
            state: 'ambiguous',
            affectedLineItemIDs: ['still-expected'],
          },
        },
      ]),
    ]).toEqual(['expected-september']);
  });
});
