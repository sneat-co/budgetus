import { describe, expect, it } from 'vitest';
import { contactActorNames } from './budget-entry-page.component';

describe('contactActorNames', () => {
  it('uses a named Space contact for an audit actor and ignores contacts without users', () => {
    expect(
      contactActorNames([
        {
          id: 'contact-1',
          brief: {
            type: 'person',
            userID: 'user-1',
            shortTitle: 'Alex',
            title: 'Alex Example',
          },
        },
        {
          id: 'vendor-1',
          brief: { type: 'company', title: 'Electric Ireland' },
        },
      ]),
    ).toEqual({ 'user-1': 'Alex' });
  });

  it('falls back from a blank short title to the full contact title', () => {
    expect(
      contactActorNames([
        {
          id: 'contact-1',
          brief: {
            type: 'person',
            userID: 'user-1',
            shortTitle: ' ',
            title: 'Alex Example',
          },
        },
      ]),
    ).toEqual({ 'user-1': 'Alex Example' });
  });
});
