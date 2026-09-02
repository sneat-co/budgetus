import {
  IBudgetWindow,
  SHARED_BUDGET_MEMBER_ID,
} from '@sneat/extension-budgetus-contract';
import {
  computeBudgetRollup,
  projectHappeningLines,
} from './budget-projection';
import {
  budgetPayerContactIDsFromRelated,
  BUDGET_PAYER_ROLE,
  hasLinkedContacts,
  happeningPayersFromRelated,
  isKnownHappeningRole,
  NON_PAYER_HAPPENING_ROLES,
  normalizeMemberIDs,
  payerVerdictOfRoles,
} from './happening-payers';
import { IHappeningSourceItem } from './budgetus-source-types';

// Every amount below is in MINOR UNITS. €40.00 is 4000.

const JAN: IBudgetWindow = { fromMonthISO: '2026-01', months: 1 };

/** A `related` map with one contactus link per entry. */
function related(
  links: Record<string, readonly string[] | undefined>,
): unknown {
  const contacts: Record<string, unknown> = {};
  for (const [key, roles] of Object.entries(links)) {
    contacts[key] = roles
      ? {
          rolesOfItem: Object.fromEntries(
            roles.map((role) => [role, { created: { by: 'u1', at: 't' } }]),
          ),
        }
      : {};
  }
  return { contactus: { contacts } };
}

/** A €40 lesson on one January date, priced per session. */
function lesson(memberIDs: readonly string[]): IHappeningSourceItem {
  return {
    happeningID: 'guitar',
    title: 'Guitar lesson',
    repeats: 'weekly',
    occurrenceDatesISO: ['2026-01-06'],
    memberIDs: [...memberIDs],
    prices: [
      {
        priceID: 'single1',
        term: { unit: 'single', length: 1 },
        amountMinor: 4000,
        currency: 'EUR',
        expenseQuantity: 1,
      },
    ],
  };
}

/** What each member is charged for the €40 lesson, in minor units. */
function chargedPerMember(
  happening: IHappeningSourceItem,
): Record<string, number> {
  const rollup = computeBudgetRollup(
    projectHappeningLines(happening, JAN),
    JAN,
  );
  const eur = rollup.byCurrency.find((c) => c.currency === 'EUR');
  return Object.fromEntries(
    (eur?.byMember ?? []).map((m) => [m.memberID, m.windowTotal.value]),
  );
}

describe('the payer vocabulary', () => {
  it('names participant as the one role that pays', () => {
    expect(BUDGET_PAYER_ROLE).toBe('participant');
  });

  it('excludes teacher, organizer and assistant from paying', () => {
    expect([...NON_PAYER_HAPPENING_ROLES].sort()).toEqual([
      'assistant',
      'organizer',
      'teacher',
    ]);
  });

  it('knows exactly the four calendarius roles', () => {
    expect(isKnownHappeningRole('participant')).toBe(true);
    expect(isKnownHappeningRole('teacher')).toBe(true);
    expect(isKnownHappeningRole('organizer')).toBe(true);
    expect(isKnownHappeningRole('assistant')).toBe(true);
    expect(isKnownHappeningRole('coach')).toBe(false);
    expect(isKnownHappeningRole('Participant')).toBe(false);
    expect(isKnownHappeningRole('')).toBe(false);
  });
});

describe('payerVerdictOfRoles', () => {
  it('treats a link with NO roles as a payer — every pre-roles happening', () => {
    expect(payerVerdictOfRoles([])).toBe('payer');
  });

  it('treats an explicit participant as a payer', () => {
    expect(payerVerdictOfRoles(['participant'])).toBe('payer');
  });

  it.each([['teacher'], ['organizer'], ['assistant']])(
    'does not charge a %s',
    (role) => {
      expect(payerVerdictOfRoles([role])).toBe('non-payer-role');
    },
  );

  it('does not charge a contact whose every role is a known non-payer', () => {
    expect(payerVerdictOfRoles(['teacher', 'organizer'])).toBe(
      'non-payer-role',
    );
  });

  it('refuses to charge a role it does not recognise', () => {
    expect(payerVerdictOfRoles(['coach'])).toBe('unrecognized-role');
  });

  it('refuses to charge when an unknown role rides beside a known one', () => {
    expect(payerVerdictOfRoles(['teacher', 'coach'])).toBe('unrecognized-role');
  });

  it('refuses to charge a blank role rather than reading it as legacy', () => {
    expect(payerVerdictOfRoles([''])).toBe('unrecognized-role');
  });

  it('still charges an explicit participant who also holds an unknown role', () => {
    // `participant` is a positive statement that this person pays. An unknown
    // role beside it adds nothing that can take that away.
    expect(payerVerdictOfRoles(['participant', 'coach'])).toBe('payer');
  });

  it('is case sensitive — the wire vocabulary is lower-case', () => {
    expect(payerVerdictOfRoles(['Participant'])).toBe('unrecognized-role');
  });
});

describe('happeningPayersFromRelated', () => {
  it('reads a role-less contact as a payer', () => {
    expect(happeningPayersFromRelated(related({ c1: undefined }))).toEqual({
      payerContactIDs: ['c1'],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [],
    });
  });

  it('separates the child who pays from the teacher who does not', () => {
    expect(
      happeningPayersFromRelated(
        related({ child1: ['participant'], teacher1: ['teacher'] }),
      ),
    ).toEqual({
      payerContactIDs: ['child1'],
      nonPayerContactIDs: ['teacher1'],
      unrecognizedRoleLinks: [],
    });
  });

  it('reports an unrecognised role instead of splitting money on it', () => {
    expect(
      happeningPayersFromRelated(
        related({ child1: ['participant'], x1: ['coach', 'sponsor'] }),
      ),
    ).toEqual({
      payerContactIDs: ['child1'],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [{ contactID: 'x1', roles: ['coach', 'sponsor'] }],
    });
  });

  it('reports only the roles it does not know, not the ones it does', () => {
    expect(
      happeningPayersFromRelated(related({ x1: ['teacher', 'coach'] })),
    ).toEqual({
      payerContactIDs: [],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [{ contactID: 'x1', roles: ['coach'] }],
    });
  });

  it('normalizes long ids, so one contact never lands in two buckets', () => {
    expect(
      happeningPayersFromRelated(related({ 'c1@space2': ['participant'] })),
    ).toEqual({
      payerContactIDs: ['c1'],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [],
    });
  });

  it('lets ONE payer link win over another link that says otherwise', () => {
    // The same person linked twice — short form as a participant, long form as
    // a teacher. Dropping them would make the other participants pay their
    // share; charging them once is what the participant link states.
    expect(
      happeningPayersFromRelated(
        related({ c1: ['participant'], 'c1@space2': ['teacher'] }),
      ),
    ).toEqual({
      payerContactIDs: ['c1'],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [],
    });
  });

  it('reports a contact whose other link is unrecognised', () => {
    expect(
      happeningPayersFromRelated(
        related({ c1: ['teacher'], 'c1@space2': ['coach'] }),
      ),
    ).toEqual({
      payerContactIDs: [],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [{ contactID: 'c1', roles: ['coach'] }],
    });
  });

  it('skips a link whose key names no contact at all', () => {
    // An empty key has no id at all, and `@space2` has none in front of the
    // separator — `normalizeMemberID` hands the whole thing back. Keeping
    // either would make a payer out of a space and hand it a share of the
    // money that belongs to the real ones.
    expect(
      happeningPayersFromRelated(
        related({
          '': ['participant'],
          '@space2': ['participant'],
          c1: undefined,
        }),
      ),
    ).toEqual({
      payerContactIDs: ['c1'],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [],
    });
  });

  it('sorts every bucket, so the split order is deterministic', () => {
    expect(
      happeningPayersFromRelated(
        related({
          c2: ['participant'],
          c1: ['participant'],
          t2: ['teacher'],
          t1: ['teacher'],
        }),
      ),
    ).toEqual({
      payerContactIDs: ['c1', 'c2'],
      nonPayerContactIDs: ['t1', 't2'],
      unrecognizedRoleLinks: [],
    });
  });

  it('sorts the reported links too', () => {
    expect(
      happeningPayersFromRelated(related({ x2: ['coach'], x1: ['sponsor'] }))
        .unrecognizedRoleLinks,
    ).toEqual([
      { contactID: 'x1', roles: ['sponsor'] },
      { contactID: 'x2', roles: ['coach'] },
    ]);
  });

  // The guards that matter: the platform's getRelatedItemIDs THROWS on these
  // shapes, and a budget must never fail to render because a happening has an
  // unusual relationship map.
  it('returns no payers for a related map with no contactus key', () => {
    const payers = happeningPayersFromRelated({
      assetus: { assets: { a1: {} } },
    });
    expect(payers.payerContactIDs).toEqual([]);
    expect(hasLinkedContacts(payers)).toBe(false);
  });

  it('returns no payers for a contactus entry with no contacts collection', () => {
    expect(
      happeningPayersFromRelated({ contactus: { groups: { g1: {} } } })
        .payerContactIDs,
    ).toEqual([]);
  });

  it('returns no payers for undefined, null and non-objects', () => {
    for (const input of [
      undefined,
      null,
      'nonsense',
      { contactus: 'nope' },
      { contactus: { contacts: 7 } },
    ]) {
      expect(happeningPayersFromRelated(input).payerContactIDs).toEqual([]);
    }
  });

  it('ignores a link whose rolesOfItem is not an object', () => {
    expect(
      happeningPayersFromRelated({
        contactus: { contacts: { c1: { rolesOfItem: 'teacher' } } },
      }),
    ).toEqual({
      payerContactIDs: ['c1'],
      nonPayerContactIDs: [],
      unrecognizedRoleLinks: [],
    });
  });

  it('ignores a link that is not an object at all', () => {
    expect(
      happeningPayersFromRelated({
        contactus: { contacts: { c1: null, c2: 7 } },
      }).payerContactIDs,
    ).toEqual(['c1', 'c2']);
  });
});

describe('budgetPayerContactIDsFromRelated', () => {
  it('is the payer list a host feeds the projection', () => {
    expect(
      budgetPayerContactIDsFromRelated(
        related({ child1: undefined, teacher1: ['teacher'] }),
      ),
    ).toEqual(['child1']);
  });
});

describe('hasLinkedContacts', () => {
  it('is false when nothing at all is linked', () => {
    expect(hasLinkedContacts(happeningPayersFromRelated(undefined))).toBe(
      false,
    );
  });

  it('is true when the only link is a non-payer', () => {
    // A lesson whose only contact is the teacher IS linked. Reporting it as
    // unlinked would send the host back to re-read the happening for
    // participants it already knows are not there.
    expect(
      hasLinkedContacts(
        happeningPayersFromRelated(related({ t1: ['teacher'] })),
      ),
    ).toBe(true);
  });

  it('is true when the only link carries an unrecognised role', () => {
    expect(
      hasLinkedContacts(happeningPayersFromRelated(related({ x1: ['coach'] }))),
    ).toBe(true);
  });
});

describe('normalizeMemberIDs', () => {
  it('dedupes the long and short forms of one contact', () => {
    expect(normalizeMemberIDs(['c1@space2', 'c1'])).toEqual(['c1']);
  });

  it('drops empties and sorts', () => {
    expect(normalizeMemberIDs(['c2', '', 'c1'])).toEqual(['c1', 'c2']);
  });

  it('returns [] for nothing', () => {
    expect(normalizeMemberIDs()).toEqual([]);
    expect(normalizeMemberIDs([])).toEqual([]);
  });
});

// ── The founder's cases, end to end ─────────────────────────────────────────
//
// "A €40 lesson with one child and the teacher must show €40 for the child —
// not €20 each with the teacher counted as a payer."

describe('what a €40 lesson charges once roles exist', () => {
  it('charges the child the whole €40 when the teacher is linked', () => {
    const payers = happeningPayersFromRelated(
      related({ child1: ['participant'], teacher1: ['teacher'] }),
    );
    expect(chargedPerMember(lesson(payers.payerContactIDs))).toEqual({
      child1: 4000,
    });
  });

  it('splits €40 in half between two children, teacher or not', () => {
    const payers = happeningPayersFromRelated(
      related({
        child1: ['participant'],
        child2: ['participant'],
        teacher1: ['teacher'],
      }),
    );
    expect(chargedPerMember(lesson(payers.payerContactIDs))).toEqual({
      child1: 2000,
      child2: 2000,
    });
  });

  it('still splits a legacy role-less lesson between its contacts', () => {
    const payers = happeningPayersFromRelated(
      related({ child1: undefined, child2: undefined }),
    );
    expect(chargedPerMember(lesson(payers.payerContactIDs))).toEqual({
      child1: 2000,
      child2: 2000,
    });
  });

  it('never charges a contact whose role it does not recognise', () => {
    const payers = happeningPayersFromRelated(
      related({ child1: ['participant'], x1: ['coach'] }),
    );
    expect(chargedPerMember(lesson(payers.payerContactIDs))).toEqual({
      child1: 4000,
    });
  });

  it('flags the unrecognised role on every line the lesson produces', () => {
    const payers = happeningPayersFromRelated(
      related({ child1: ['participant'], x1: ['coach'] }),
    );
    const lines = projectHappeningLines(
      {
        ...lesson(payers.payerContactIDs),
        unrecognizedRoleLinks: payers.unrecognizedRoleLinks,
      },
      JAN,
    );
    expect(lines).toHaveLength(1);
    expect(lines[0].unrecognizedRoleLinks).toEqual([
      { contactID: 'x1', roles: ['coach'] },
    ]);
  });

  it('carries no flag when every role is understood', () => {
    const payers = happeningPayersFromRelated(
      related({ child1: ['participant'], teacher1: ['teacher'] }),
    );
    const lines = projectHappeningLines(
      {
        ...lesson(payers.payerContactIDs),
        unrecognizedRoleLinks: payers.unrecognizedRoleLinks,
      },
      JAN,
    );
    expect(lines[0].unrecognizedRoleLinks).toBeUndefined();
  });

  it('shows the whole €40 as shared when NOBODY pays', () => {
    // A lesson linked only to its teacher still costs the household €40. It
    // has no payer to attribute that to, so it lands in the shared bucket —
    // never split across the people who are not paying it.
    const payers = happeningPayersFromRelated(
      related({ teacher1: ['teacher'] }),
    );
    expect(payers.payerContactIDs).toEqual([]);
    const rollup = computeBudgetRollup(
      projectHappeningLines(lesson(payers.payerContactIDs), JAN),
      JAN,
    );
    const eur = rollup.byCurrency[0];
    expect(eur.windowTotal).toEqual({ currency: 'EUR', value: 4000 });
    expect(eur.byMember).toEqual([
      {
        memberID: SHARED_BUDGET_MEMBER_ID,
        regularMonthlyTotal: { currency: 'EUR', value: 4000 },
        windowTotal: { currency: 'EUR', value: 4000 },
      },
    ]);
  });
});
