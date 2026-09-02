/**
 * The key an override is stored under, which is NOT always the id of the line
 * it applies to.
 *
 * A happening budget line's id ends in the month it falls in
 * (`happening:{happeningID}:{priceID}:{occurrenceMonthISO}`), because a weekly
 * class produces one line per month. An override keyed that way is a statement
 * about January — so a member had to set the same target twelve times and watch
 * it silently lapse in the thirteenth month.
 *
 * The override key drops the month: `happening:{happeningID}:{priceID}`. A
 * target set on a class is a statement about the class. One key, every month.
 *
 * Everything else keeps its own line id. An asset renewal
 * (`asset-renewal:{assetID}:{kind}:{dueOn}`) already names one event that
 * happens once, so it is already at series level.
 */

/** First segment of a happening line id / override key. */
export const HAPPENING_LINE_PREFIX = 'happening';

const SEPARATOR = ':';

/** Segments in a full happening LINE id: prefix, happening, price, month. */
const HAPPENING_LINE_SEGMENTS = 4;

/** Segments in a happening OVERRIDE key: prefix, happening, price. */
const HAPPENING_SERIES_SEGMENTS = 3;

/**
 * The override key for one price of one happening, covering every month.
 *
 * The backend builds the same string (`NewHappeningSeriesOverrideID`) and
 * refuses to store a four-segment happening id, so a per-month key cannot creep
 * back in from either side.
 */
export function happeningSeriesOverrideKey(
  happeningID: string,
  priceID: string,
): string {
  return [HAPPENING_LINE_PREFIX, happeningID, priceID].join(SEPARATOR);
}

/**
 * The override key a budget line should be saved under.
 *
 * For a happening line this drops the month segment; for anything else the line
 * id IS the key. A happening id that is already series-length is returned
 * unchanged, so calling this twice is safe.
 */
export function overrideKeyForLineID(lineID: string): string {
  if (!lineID.startsWith(HAPPENING_LINE_PREFIX + SEPARATOR)) {
    return lineID;
  }
  const segments = lineID.split(SEPARATOR);
  return segments.length === HAPPENING_LINE_SEGMENTS
    ? segments.slice(0, HAPPENING_SERIES_SEGMENTS).join(SEPARATOR)
    : lineID;
}

/**
 * Why `key` cannot be stored, or `undefined` if it can.
 *
 * `:` is the separator, so a happening id or price id that contains one makes
 * the key ambiguous and `overrideKeyForLineID` cannot find the month boundary.
 * Left unchecked this fails in two different ways depending on which store is
 * bound — silently per-month against localStorage, and as an opaque 400 from
 * the backend's series-level check against the shared store. Neither tells the
 * member anything. Both stores call this first so the failure is one message,
 * the same message, and about the actual cause.
 *
 * A `/` cannot be a Firestore document id at all, so it is refused for every
 * key kind rather than just happenings.
 */
export function overrideKeyProblem(key: string): string | undefined {
  if (!key) {
    return 'an override key must not be empty';
  }
  if (key.includes('/')) {
    return `an override key must not contain "/" (key: ${key})`;
  }
  if (!key.startsWith(HAPPENING_LINE_PREFIX + SEPARATOR)) {
    return undefined;
  }
  if (key.split(SEPARATOR).length !== HAPPENING_SERIES_SEGMENTS) {
    return (
      'a happening override key must be exactly ' +
      `"${HAPPENING_LINE_PREFIX}:{happeningID}:{priceID}" — ` +
      `"${key}" is not, which usually means the happening id or price id ` +
      'contains a ":"'
    );
  }
  return undefined;
}

/**
 * Throws if `key` cannot be stored. Called by every store before a write, so a
 * bad key is rejected here rather than degrading differently per backend.
 */
export function assertStorableOverrideKey(key: string): void {
  const problem = overrideKeyProblem(key);
  if (problem) {
    throw new Error(`budgetus: ${problem}`);
  }
}
