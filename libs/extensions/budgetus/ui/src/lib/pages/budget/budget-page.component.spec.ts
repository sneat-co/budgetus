import { describe, expect, it } from 'vitest';
import { contactNames } from './budget-page.component';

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
