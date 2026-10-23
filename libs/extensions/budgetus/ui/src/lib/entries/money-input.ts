export function assertValidAmountMinor(value: number): void {
  if (!Number.isSafeInteger(value) || value <= 0)
    throw new Error('Amount must be a positive safe integer in minor units');
}

export function parseMajorAmountToMinor(value: string): number {
  const normalized = value.trim();
  if (!/^(?:0|[1-9]\d*)(?:\.\d{1,2})?$/.test(normalized))
    throw new Error('Enter a positive amount with at most 2 decimal places');
  const [whole, fraction = ''] = normalized.split('.');
  const amount = Number(whole) * 100 + Number(fraction.padEnd(2, '0'));
  assertValidAmountMinor(amount);
  return amount;
}

export function formatMinorAmount(amountMinor: number): string {
  if (!Number.isSafeInteger(amountMinor))
    throw new Error('Money must use safe integer minor units');
  const value = BigInt(amountMinor);
  const absolute = value < 0n ? -value : value;
  return `${value < 0n ? '-' : ''}${absolute / 100n}.${String(absolute % 100n).padStart(2, '0')}`;
}
