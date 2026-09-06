import { describe, expect, it, vi } from 'vitest';
import { FrozenEntryCommand } from './frozen-entry-command';

describe('FrozenEntryCommand', () => {
  it('retries the byte-identical command after an uncertain failure', async () => {
    const command = new FrozenEntryCommand<
      { operationID: string; expectedRevision: number },
      number
    >();
    const original = { operationID: 'op-1', expectedRevision: 3 };
    await expect(
      command.send(original, () => Promise.reject(new Error('timeout'))),
    ).rejects.toThrow('timeout');
    const sender = vi.fn().mockResolvedValue(4);
    await expect(
      command.send({ operationID: 'op-2', expectedRevision: 4 }, sender),
    ).resolves.toBe(4);
    expect(sender).toHaveBeenCalledWith(original);
    expect(command.pending).toBe(false);
  });
});
