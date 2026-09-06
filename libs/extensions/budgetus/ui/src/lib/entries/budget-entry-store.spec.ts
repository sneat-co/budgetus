import { assetAttributionTitle } from './budget-entry-store';

describe('assetAttributionTitle', () => {
  it('uses the actual Assetus name field', () => {
    expect(assetAttributionTitle('asset-1', { name: 'Shared home' })).toBe(
      'Shared home',
    );
  });

  it('falls back through legacy labels and finally the ID', () => {
    expect(assetAttributionTitle('asset-1', { title: 'Car' })).toBe('Car');
    expect(
      assetAttributionTitle('asset-1', { brief: { title: 'House' } }),
    ).toBe('House');
    expect(assetAttributionTitle('asset-1', undefined)).toBe('asset-1');
  });
});
