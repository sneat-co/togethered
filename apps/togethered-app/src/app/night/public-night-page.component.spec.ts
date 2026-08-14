import { TestBed } from '@angular/core/testing';
import { Auth } from '@angular/fire/auth';
import { ActivatedRoute, provideRouter, Router } from '@angular/router';
import { SneatApiService } from '@sneat/api';
import { of, throwError } from 'rxjs';
import { vi } from 'vitest';
import { PublicNightPageComponent } from './public-night-page.component';

const authState = vi.hoisted(() => ({ listener: undefined as ((user: unknown) => void) | undefined }));

vi.mock('@angular/fire/auth', () => {
  class Auth {}
  return {
    Auth,
    onAuthStateChanged: (_auth: unknown, listener: (user: unknown) => void) => {
      authState.listener = listener;
      return () => { authState.listener = undefined; };
    },
  };
});

describe('PublicNightPageComponent', () => {
  const endpoint = 'api4togd/nights/spot/2026-08-15';
  const auth = { currentUser: null as { uid: string; getIdToken: () => Promise<string> } | null };
  const api = {
    getAsAnonymous: vi.fn(),
    get: vi.fn(),
    post: vi.fn(),
    setApiAuthToken: vi.fn(),
  };

  beforeEach(() => {
    sessionStorage.clear();
    auth.currentUser = null;
    authState.listener = undefined;
    api.getAsAnonymous.mockReset();
    api.get.mockReset();
    api.post.mockReset();
    api.setApiAuthToken.mockReset();
    api.getAsAnonymous.mockReturnValue(of({
      spotID: 'spot', title: 'Games', date: '2026-08-15', activities: ['board games'], attendanceCount: 0,
    }));
    api.get.mockReturnValue(of({
      spotID: 'spot', title: 'Games', date: '2026-08-15', activities: ['board games'], attendanceCount: 0,
    }));
    api.post.mockReturnValue(of({
      spotID: 'spot', title: 'Games', date: '2026-08-15', activities: ['board games'], attendanceCount: 1,
      currentIntent: { id: 'intent', likelihood: 'likely', arrivalTime: '19:00', note: 'See you there' },
    }));
    TestBed.configureTestingModule({
      imports: [PublicNightPageComponent],
      providers: [
        provideRouter([]),
        { provide: Auth, useValue: auth },
        { provide: SneatApiService, useValue: api },
        { provide: ActivatedRoute, useValue: { snapshot: { paramMap: new Map([['spotID', 'spot'], ['date', '2026-08-15']]) } } },
      ],
    });
  });

  it('uses the login fragment, preserves the draft, then restores and posts it once after auth', async () => {
    const fixture = TestBed.createComponent(PublicNightPageComponent);
    const component = fixture.componentInstance;
    const router = TestBed.inject(Router);
    const navigate = vi.spyOn(router, 'navigate').mockResolvedValue(true);

    fixture.detectChanges();
    await fixture.whenStable();
    expect(api.getAsAnonymous).toHaveBeenCalledWith(endpoint);
    component['draftForm'].setValue({ activities: 'board games', likelihood: 'likely', arrivalTime: '19:00', note: 'See you there' });

    await component['submit']();
    expect(navigate).toHaveBeenCalledWith(['/login'], {
      fragment: router.url,
      queryParams: { reason: 'Sign in to submit your attendance — your draft is saved' },
    });
    expect(sessionStorage.getItem('togethered.night-draft:spot/2026-08-15')).toContain('See you there');

    auth.currentUser = { uid: 'participant', getIdToken: vi.fn().mockResolvedValue('id-token') };
    authState.listener?.(auth.currentUser);
    await fixture.whenStable();
    expect(api.setApiAuthToken).toHaveBeenCalledWith('id-token');
    expect(api.post).toHaveBeenCalledWith(endpoint, {
      activities: ['board games'], likelihood: 'likely', arrivalTime: '19:00', note: 'See you there', visibility: 'public',
    });
    expect(sessionStorage.getItem('togethered.night-draft:spot/2026-08-15')).toBeNull();
    expect(api.post).toHaveBeenCalledTimes(1);
  });

  it('keeps the cold read aggregate-only, then retrieves only the signed-in visitor intent', async () => {
    api.getAsAnonymous.mockReturnValue(of({
      spotID: 'spot', title: 'Games', date: '2026-08-15', activities: ['board games'], attendanceCount: 3,
    }));
    api.get.mockReturnValue(of({
      spotID: 'spot', title: 'Games', date: '2026-08-15', activities: ['board games'], attendanceCount: 3,
      currentIntent: { id: 'mine', likelihood: 'yes', arrivalTime: '19:30', note: 'My note' },
    }));
    const fixture = TestBed.createComponent(PublicNightPageComponent);
    fixture.detectChanges();
    await fixture.whenStable();
    expect(api.getAsAnonymous).toHaveBeenCalledWith(endpoint);
    expect(api.get).not.toHaveBeenCalled();

    auth.currentUser = { uid: 'participant', getIdToken: vi.fn().mockResolvedValue('id-token') };
    authState.listener?.(auth.currentUser);
    await fixture.whenStable();
    expect(api.get).toHaveBeenCalledWith(endpoint);
    expect(fixture.nativeElement.textContent).toContain('You’re marked');
    expect(fixture.nativeElement.textContent).toContain('3');
  });

  it('retries the authenticated refresh after a transient token or API failure', async () => {
    const fixture = TestBed.createComponent(PublicNightPageComponent);
    const component = fixture.componentInstance;
    fixture.detectChanges();
    await fixture.whenStable();
    api.get.mockReturnValueOnce(throwError(() => new Error('temporary failure')));

    auth.currentUser = { uid: 'participant', getIdToken: vi.fn().mockResolvedValue('id-token') };
    await component['loadAuthenticatedNight']();
    expect(api.get).toHaveBeenCalledTimes(1);

    await component['loadAuthenticatedNight']();
    expect(api.get).toHaveBeenCalledTimes(2);
  });
});
