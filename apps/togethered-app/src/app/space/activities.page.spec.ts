import { SNEAT_FIREBASE_AUTH } from '@sneat/core';
import { TestBed } from '@angular/core/testing';
import {
  ActivatedRoute,
  convertToParamMap,
  provideRouter,
} from '@angular/router';
import { SneatApiService } from '@sneat/api';
import { vi } from 'vitest';
import { of, throwError } from 'rxjs';
import { ActivitiesPage } from './activities.page';

describe('Space activities', () => {
  const post = vi.fn();
  const route = {
    snapshot: {
      pathFromRoot: [{ paramMap: convertToParamMap({ spaceID: 'club' }) }],
      queryParamMap: convertToParamMap({ event: 'game', date: '2026-03-24' }),
    },
  };
  beforeEach(() => {
    post.mockReset();
    TestBed.configureTestingModule({
      imports: [ActivitiesPage],
      providers: [
        provideRouter([]),
        { provide: ActivatedRoute, useValue: route },
        {
          provide: SNEAT_FIREBASE_AUTH,
          useValue: { currentUser: { getIdToken: async () => 'test' } },
        },
        {
          provide: SneatApiService,
          useValue: { post, setApiAuthToken: vi.fn() },
        },
      ],
    });
  });
  it('binds RSVP to the event address without claiming a contact or role', async () => {
    post.mockReturnValue(
      of({
        Watch: {},
        Status: 'member',
        Me: 'p',
        People: { p: 'Player' },
        States: { p: 'member' },
      }),
    );
    const page = TestBed.runInInjectionContext(() => new ActivitiesPage());
    await page.run('rsvp', { Answer: 'yes', Limit: 500 });
    expect(post).toHaveBeenCalledWith('api4togd/activities', {
      Space: 'club',
      Event: 'game',
      Date: '2026-03-24',
      Action: 'rsvp',
      Answer: 'yes',
      Limit: 500,
    });
    expect(page.data()?.Players).toEqual([]);
    expect(page.shift('2026-03-24', 7)).toBe('2026-03-31');
    post.mockReturnValue(throwError(() => new Error('lost access')));
    await page.run('view');
    expect(page.data()).toBeNull();
    expect(page.busy()).toBe(false);
    expect(page.message()).toContain('Refresh');
  });
  it('refreshes after requesting access and keeps pending members out of the roster', async () => {
    post.mockReturnValue(of({ Watch: {}, Status: 'pending' }));
    const page = TestBed.runInInjectionContext(() => new ActivitiesPage());
    await page.run('join');
    expect(post.mock.calls.map((c) => c[1].Action)).toEqual(['join', 'view']);
    expect(page.data()?.Status).toBe('pending');
  });
  it('shows a join request instead of the roster in a closed group', async () => {
    post.mockReturnValue(of({ Watch: {}, Status: '', Open: false }));
    const fixture = TestBed.createComponent(ActivitiesPage);
    fixture.detectChanges();
    await vi.waitFor(() => expect(fixture.componentInstance.busy()).toBe(false));
    fixture.detectChanges();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.textContent).toContain('Request to join');
    expect(root.textContent).not.toContain('Check-in');
    expect(root.textContent).not.toContain('Group settings');
    fixture.destroy();
  });
});
