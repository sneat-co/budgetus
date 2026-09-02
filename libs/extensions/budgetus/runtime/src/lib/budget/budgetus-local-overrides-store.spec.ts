import { TestBed } from '@angular/core/testing';
import { firstValueFrom } from 'rxjs';
import { take, toArray } from 'rxjs/operators';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';
import { LocalBudgetusOverridesStore } from './budgetus-local-overrides-store';

const SPACE = 'space1';
const KEY = 'happening:hap1:month1';

function createStore(): LocalBudgetusOverridesStore {
  TestBed.configureTestingModule({
    providers: [LocalOverridesStorage, LocalBudgetusOverridesStore],
  });
  return TestBed.inject(LocalBudgetusOverridesStore);
}

describe('LocalBudgetusOverridesStore', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  it('starts empty', async () => {
    const overrides = await firstValueFrom(createStore().load(SPACE));
    expect(overrides).toEqual({});
  });

  it('reads back what it saved', async () => {
    const store = createStore();
    await store.save(SPACE, KEY, {
      targetAmount: { currency: 'EUR', value: 7000 },
    });

    const overrides = await firstValueFrom(store.load(SPACE));
    expect(overrides[KEY].targetAmount).toEqual({
      currency: 'EUR',
      value: 7000,
    });
  });

  it('keeps the surprise flag on this device, alongside the target', async () => {
    // Everything stays local in this store — that is the whole point of it.
    const store = createStore();
    await store.save(SPACE, KEY, { isSurprise: true });
    await store.save(SPACE, KEY, {
      targetAmount: { currency: 'EUR', value: 7000 },
    });

    const overrides = await firstValueFrom(store.load(SPACE));
    expect(overrides[KEY]).toEqual({
      isSurprise: true,
      targetAmount: { currency: 'EUR', value: 7000 },
    });
  });

  it('re-emits after a save, so an open budget page re-derives', async () => {
    const store = createStore();
    const emissions = firstValueFrom(
      store.load(SPACE).pipe(take(2), toArray()),
    );
    await store.save(SPACE, KEY, {
      targetAmount: { currency: 'EUR', value: 7000 },
    });

    const [before, after] = await emissions;
    expect(before).toEqual({});
    expect(after[KEY].targetAmount?.value).toBe(7000);
  });

  it('removes an override entirely on delete', async () => {
    const store = createStore();
    await store.save(SPACE, KEY, {
      targetAmount: { currency: 'EUR', value: 7000 },
      isSurprise: true,
    });
    await store.delete(SPACE, KEY);

    expect(await firstValueFrom(store.load(SPACE))).toEqual({});
  });

  it('succeeds when deleting something that is not there', async () => {
    const store = createStore();
    await expect(store.delete(SPACE, 'never:set')).resolves.toBeUndefined();
  });

  it('keeps two spaces apart', async () => {
    const store = createStore();
    await store.save(SPACE, KEY, {
      targetAmount: { currency: 'EUR', value: 7000 },
    });

    expect(await firstValueFrom(store.load('space2'))).toEqual({});
  });

  it('uses the unchanged v2 storage key', () => {
    // The v2 key is what makes the migration an import of readable data rather
    // than a rescue. Bumping it here would silently orphan every saved target.
    createStore();
    const storage = TestBed.inject(LocalOverridesStorage);
    expect(storage.storageKey(SPACE)).toBe('budgetus:overrides:v2:space1');
  });

  it('survives unreadable stored data instead of taking the page down', async () => {
    const store = createStore();
    localStorage.setItem(
      TestBed.inject(LocalOverridesStorage).storageKey(SPACE),
      'not json',
    );

    expect(await firstValueFrom(store.load(SPACE))).toEqual({});
  });
});
