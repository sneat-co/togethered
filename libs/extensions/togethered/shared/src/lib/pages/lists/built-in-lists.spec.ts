import { builtInListGroups } from './built-in-lists';

describe('builtInListGroups', () => {
  it('keeps the canonical personal SpaceType on the built-in-list path', () => {
    expect(builtInListGroups('personal')).toHaveLength(2);
    expect(builtInListGroups('family')).toHaveLength(2);
  });
});
