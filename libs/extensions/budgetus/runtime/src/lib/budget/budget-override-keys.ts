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
