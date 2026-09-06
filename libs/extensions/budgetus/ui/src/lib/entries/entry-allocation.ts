import { IBudgetEntryAllocation } from './budget-entry';

export function allocateEntryAmount(
  amountMinor: number,
  ids: readonly string[],
  original: readonly IBudgetEntryAllocation[],
): IBudgetEntryAllocation[] {
  if (!ids.length) return [];
  const originalByID = new Map(
    original.map((item) => [item.id, item.amountMinor]),
  );
  const sameSet =
    original.length === ids.length && ids.every((id) => originalByID.has(id));
  const originalTotal = original.reduce(
    (sum, item) => sum + BigInt(item.amountMinor),
    0n,
  );
  if (sameSet && originalTotal > 0n) {
    const amount = BigInt(amountMinor);
    const allocations = ids.map((id, index) => {
      const product = amount * BigInt(originalByID.get(id) ?? 0);
      return {
        id,
        index,
        amountMinor: product / originalTotal,
        remainder: product % originalTotal,
      };
    });
    let left =
      amount - allocations.reduce((sum, item) => sum + item.amountMinor, 0n);
    for (const item of [...allocations].sort((a, b) =>
      a.remainder === b.remainder
        ? a.index - b.index
        : a.remainder > b.remainder
          ? -1
          : 1,
    )) {
      if (left === 0n) break;
      item.amountMinor += 1n;
      left -= 1n;
    }
    return allocations.map(({ id, amountMinor: value }) => ({
      id,
      amountMinor: Number(value),
    }));
  }
  const base = Math.floor(amountMinor / ids.length);
  const remainder = amountMinor % ids.length;
  return ids.map((id, index) => ({
    id,
    amountMinor: base + (index < remainder ? 1 : 0),
  }));
}
