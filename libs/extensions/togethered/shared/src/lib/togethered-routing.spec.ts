import { togetheredRoutes } from './togethered-routing';

describe('togetheredRoutes', () => {
  it('exposes the lists overview route', () => {
    expect(togetheredRoutes.some((r) => r.path === 'lists')).toBe(true);
  });

  it('exposes the list detail route with listType + listID params', () => {
    expect(
      togetheredRoutes.some((r) => r.path === 'list/:listType/:listID'),
    ).toBe(true);
  });

  it('lazy-loads every route via loadComponent', () => {
    for (const route of togetheredRoutes) {
      expect(typeof route.loadComponent).toBe('function');
    }
  });
});
