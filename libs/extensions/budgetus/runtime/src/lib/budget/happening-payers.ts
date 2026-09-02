import { normalizeMemberID } from '@sneat/extension-budgetus-contract';
import { IUnrecognizedRoleLink } from './budgetus-source-types';

// WHO PAYS for a happening — the one rule the per-member cost split runs on.
//
// A happening's `related` map links contacts to it, and calendarius now records
// WHY each contact is linked: `rolesOfItem` carries a role from its closed
// vocabulary — `participant` (the default), `teacher`, `organizer`,
// `assistant`.
//
// Being linked is NOT the same as owing money. Before roles existed every link
// was a participant, so "every related contact pays an equal share" was a
// correct reading of the data. It stops being correct the moment a school links
// the teacher of a lesson: a €40 lesson with one child and their teacher would
// show €20 each, with the teacher billed for teaching.
//
// This is the whole reason the rule lives HERE rather than in a host: two
// implementations of "who pays" are two chances for the budget page and the
// member page to charge different people. The host maps records into source
// items; it does not get to decide who a cost belongs to.
//
// ── Which way this rule fails ───────────────────────────────────────────────
// Excluding a contact does NOT reduce the total — it re-splits the same money
// across fewer people, so a wrong exclusion OVERCHARGES the others and a wrong
// inclusion UNDERCHARGES them. Neither is safe, so the rule never guesses:
// a role it does not recognise makes the contact a non-payer AND is reported on
// every line the happening produces (see {@link IUnrecognizedRoleLink}). The
// split is then visibly incomplete instead of quietly wrong.

/**
 * The role that makes a linked contact pay a share of the happening's cost.
 *
 * This is calendarius' default role: a participant added without one is stored
 * with exactly this value, and every happening created before the vocabulary
 * existed has no role at all — which reads the same way. See
 * {@link payerVerdictOfRoles}.
 */
export const BUDGET_PAYER_ROLE = 'participant';

/**
 * The roles that link a contact to a happening WITHOUT making them owe anything.
 *
 * The teacher of a lesson, the organizer of a trip and their assistant are all
 * there to run it, not to be billed for it.
 */
export const NON_PAYER_HAPPENING_ROLES: readonly string[] = [
  'teacher',
  'organizer',
  'assistant',
];

/**
 * True for a role this build understands — calendarius' closed vocabulary.
 *
 * Deliberately exact and case-sensitive: the backend stores these lower-case
 * literals and refuses anything else, so `"Participant"` is not a participant
 * with unusual capitalisation — it is data no calendarius client wrote, and
 * guessing what it means is guessing with somebody's money.
 */
export function isKnownHappeningRole(role: string): boolean {
  return role === BUDGET_PAYER_ROLE || NON_PAYER_HAPPENING_ROLES.includes(role);
}

/**
 * What a set of roles says about whether their holder pays.
 *
 * - `payer` — this contact owes an equal share.
 * - `non-payer-role` — linked for a known reason that is not paying.
 * - `unrecognized-role` — at least one role this build cannot interpret. Not
 *   charged, and reported rather than absorbed silently.
 */
export type PayerVerdict = 'payer' | 'non-payer-role' | 'unrecognized-role';

/**
 * The payer rule, as one function.
 *
 * 1. **No roles at all → payer.** Every happening written before the role
 *    vocabulary existed looks like this, and the whole deployed corpus is
 *    participants. Reading those as "role unknown" would stop the budget
 *    attributing anything to anyone.
 * 2. **`participant` present → payer.** A positive statement that this person
 *    owes a share. It wins even beside a role this build does not know: an
 *    uninterpretable extra role cannot revoke an explicit one.
 * 3. **Every role a known non-payer → not charged.** The teacher case.
 * 4. **Anything else → not charged, and reported.** One unrecognised role is
 *    enough, and so is a blank one: a `rolesOfItem` key that is not a role is
 *    not evidence of a legacy participant, it is evidence of data nothing in
 *    this fleet wrote.
 */
export function payerVerdictOfRoles(roles: readonly string[]): PayerVerdict {
  if (roles.length === 0) {
    return 'payer';
  }
  if (roles.includes(BUDGET_PAYER_ROLE)) {
    return 'payer';
  }
  return roles.every((role) => NON_PAYER_HAPPENING_ROLES.includes(role))
    ? 'non-payer-role'
    : 'unrecognized-role';
}

/**
 * Every contact linked to a happening, sorted into who pays and who does not.
 *
 * The three buckets are disjoint and every id is the SHORT form, so a contact
 * that arrives twice (once as `c1`, once as `c1@space2`) is one entry.
 */
export interface IHappeningPayers {
  /** Contacts the cost is split across. Empty means nobody — see below. */
  readonly payerContactIDs: readonly string[];
  /** Contacts linked for a known reason that is not paying. */
  readonly nonPayerContactIDs: readonly string[];
  /** Contacts left out because their role could not be interpreted. */
  readonly unrecognizedRoleLinks: readonly IUnrecognizedRoleLink[];
}

/** Distinct, normalized, non-empty member ids, in a stable order. */
export function normalizeMemberIDs(memberIDs?: readonly string[]): string[] {
  if (!memberIDs?.length) {
    return [];
  }
  const seen = new Set<string>();
  for (const id of memberIDs) {
    const normalized = normalizeMemberID(id);
    if (normalized) {
      seen.add(normalized);
    }
  }
  return Array.from(seen).sort((a, b) => a.localeCompare(b));
}

/**
 * The `contactus/contacts` links of a `related` map — guarded.
 *
 * `related` is keyed `{module}/{collection}/{itemID}`, and a happening can carry
 * related items with no `contactus` key at all. The platform's own
 * `getRelatedItemIDs` throws on that shape, so everything here reads the map
 * defensively: a budget must never fail to render because a happening has an
 * unusual relationship map.
 */
function relatedContactLinks(related: unknown): Record<string, unknown> {
  if (!related || typeof related !== 'object') {
    return {};
  }
  const contactus = (related as Record<string, unknown>)['contactus'];
  if (!contactus || typeof contactus !== 'object') {
    return {};
  }
  const contacts = (contactus as Record<string, unknown>)['contacts'];
  if (!contacts || typeof contacts !== 'object') {
    return {};
  }
  return contacts as Record<string, unknown>;
}

/**
 * The role names on one contact link.
 *
 * A link with no `rolesOfItem`, or one whose `rolesOfItem` is not an object, is
 * read as role-less — which {@link payerVerdictOfRoles} treats as the legacy
 * participant every pre-vocabulary happening is made of.
 */
function rolesOfLink(link: unknown): string[] {
  if (!link || typeof link !== 'object') {
    return [];
  }
  const roles = (link as Record<string, unknown>)['rolesOfItem'];
  if (!roles || typeof roles !== 'object') {
    return [];
  }
  return Object.keys(roles as Record<string, unknown>);
}

interface IContactLinkState {
  readonly verdicts: Set<PayerVerdict>;
  readonly unknownRoles: Set<string>;
}

/**
 * Sorts a happening's linked contacts into payers, non-payers and links whose
 * role this build cannot interpret.
 *
 * A contact linked more than once (short form and long form, or in two roles)
 * is resolved ONCE, and a `payer` verdict on any of its links wins: dropping
 * someone the data explicitly calls a participant would hand their share to the
 * other participants. Otherwise an unrecognised role wins over a known
 * non-payer one, so the uninterpretable link is the one that gets reported.
 */
export function happeningPayersFromRelated(related: unknown): IHappeningPayers {
  const byContactID = new Map<string, IContactLinkState>();
  for (const [key, link] of Object.entries(relatedContactLinks(related))) {
    // `normalizeMemberID` returns a key that STARTS with '@' unchanged — there
    // is no id in front of the separator to take — so without this guard a
    // malformed key would become a payer named after a space and take a share
    // of the money from the real ones. dbo4linkage writes `itemID` or
    // `itemID@spaceID` and never this, but a budget must not be able to grow a
    // phantom payer out of a bad key.
    const contactID = normalizeMemberID(key);
    if (!contactID || contactID.startsWith('@')) {
      continue;
    }
    const state = byContactID.get(contactID) ?? {
      verdicts: new Set<PayerVerdict>(),
      unknownRoles: new Set<string>(),
    };
    const roles = rolesOfLink(link);
    state.verdicts.add(payerVerdictOfRoles(roles));
    for (const role of roles) {
      if (!isKnownHappeningRole(role)) {
        state.unknownRoles.add(role);
      }
    }
    byContactID.set(contactID, state);
  }

  const payerContactIDs: string[] = [];
  const nonPayerContactIDs: string[] = [];
  const unrecognizedRoleLinks: IUnrecognizedRoleLink[] = [];
  for (const [contactID, state] of byContactID) {
    if (state.verdicts.has('payer')) {
      payerContactIDs.push(contactID);
    } else if (state.verdicts.has('unrecognized-role')) {
      unrecognizedRoleLinks.push({
        contactID,
        roles: Array.from(state.unknownRoles).sort((a, b) =>
          a.localeCompare(b),
        ),
      });
    } else {
      nonPayerContactIDs.push(contactID);
    }
  }

  const byID = (a: string, b: string) => a.localeCompare(b);
  return {
    payerContactIDs: payerContactIDs.sort(byID),
    nonPayerContactIDs: nonPayerContactIDs.sort(byID),
    unrecognizedRoleLinks: unrecognizedRoleLinks.sort((a, b) =>
      byID(a.contactID, b.contactID),
    ),
  };
}

/**
 * The contact ids a happening's cost is split across.
 *
 * This is what a host feeds `IHappeningSourceItem.memberIDs` — NOT every
 * related contact, and never the platform's `getRelatedItemIDs`, which throws
 * on a related map that has no `contactus` key.
 */
export function budgetPayerContactIDsFromRelated(related: unknown): string[] {
  return [...happeningPayersFromRelated(related).payerContactIDs];
}

/**
 * True when the happening has any contact linked to it at all, whatever role.
 *
 * A host that re-reads a happening to recover participants it thinks are
 * missing must ask this rather than "are there payers?": a lesson linked only
 * to its teacher genuinely has no payer, and re-reading it every time would be
 * a round trip that can never find one.
 */
export function hasLinkedContacts(payers: IHappeningPayers): boolean {
  return (
    payers.payerContactIDs.length > 0 ||
    payers.nonPayerContactIDs.length > 0 ||
    payers.unrecognizedRoleLinks.length > 0
  );
}
