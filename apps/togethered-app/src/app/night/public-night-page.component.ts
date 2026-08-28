import { Component, OnDestroy, OnInit, inject, signal } from '@angular/core';
import { ReactiveFormsModule, FormControl, FormGroup, Validators } from '@angular/forms';
import { onAuthStateChanged } from 'firebase/auth';
import { ActivatedRoute, Router } from '@angular/router';
import { IonButton } from '@ionic/angular/ion-button';
import { IonContent } from '@ionic/angular/ion-content';
import { IonHeader } from '@ionic/angular/ion-header';
import { IonSpinner } from '@ionic/angular/ion-spinner';
import { IonTitle } from '@ionic/angular/ion-title';
import { IonToolbar } from '@ionic/angular/ion-toolbar';
import { SneatApiService } from '@sneat/api';
import { SNEAT_FIREBASE_AUTH } from '@sneat/core';
import { firstValueFrom } from 'rxjs';

interface NightView {
  spotID: string;
  title: string;
  location?: string;
  date: string;
  activities: string[];
  attendanceCount: number;
  currentIntent?: IntentView;
}

interface IntentView {
  id: string;
  likelihood: string;
  arrivalTime: string;
  note?: string;
}

type Draft = { activities: string[]; likelihood: string; arrivalTime: string; note: string; visibility: 'public' };

// Public night lifecycle:
// entry: /nights/:spotID/:date (including a cold share link); validation: the
// draft stays local until Submit; progress: controls disable while the API runs;
// output: POST returns the canonical night view; exit: success remains on this
// stable URL, Cancel clears only the local draft, errors remain visible in place.
@Component({
  selector: 'togethered-public-night-page',
  imports: [ReactiveFormsModule, IonHeader, IonToolbar, IonTitle, IonContent, IonButton, IonSpinner],
  template: `
    <ion-header><ion-toolbar><ion-title>ToGethered game night</ion-title></ion-toolbar></ion-header>
    <ion-content class="ion-padding">
      @if (loading()) { <ion-spinner aria-label="Loading game night" /> }
      @if (error()) { <p role="alert">{{ error() }}</p> }
      @if (night(); as current) {
        <h1>{{ current.title }}</h1>
        <p>{{ current.date }}@if (current.location) { · {{ current.location }} }</p>
        <p><strong>{{ current.attendanceCount }}</strong> people have said they may be there.</p>
        @if (current.currentIntent; as intent) {
          <p role="status">You’re marked <strong>{{ intent.likelihood }}</strong> for {{ intent.arrivalTime }}.</p>
        }
        <form [formGroup]="draftForm" (ngSubmit)="submit()">
          <h2>{{ current.currentIntent ? 'Update your plan' : 'Will you join?' }}</h2>
          <label>Activity
            <select formControlName="activities">
              @for (activity of current.activities; track activity) { <option [value]="activity">{{ activity }}</option> }
            </select>
          </label>
          <label>Intent
            <select formControlName="likelihood"><option value="yes">I’m in</option><option value="likely">Likely</option><option value="maybe">Maybe</option></select>
          </label>
          <label>Arrival time <input type="time" formControlName="arrivalTime" /></label>
          <label>Note (optional) <input type="text" formControlName="note" maxlength="280" /></label>
          <p>Your response contributes to the public attendance count on this link. Names are not shown.</p>
          @if (draftForm.invalid && draftForm.touched) { <p role="alert">Choose an activity and arrival time.</p> }
          <ion-button type="submit" [disabled]="draftForm.invalid || submitting()">@if (submitting()) { Saving… } @else { Submit attendance }</ion-button>
          <ion-button type="button" fill="clear" [disabled]="submitting()" (click)="cancel()">Cancel</ion-button>
        </form>
      }
    </ion-content>
  `,
})
export class PublicNightPageComponent implements OnInit, OnDestroy {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly auth = inject(SNEAT_FIREBASE_AUTH);
  private readonly api = inject(SneatApiService);
  private removeAuthListener?: () => void;
  private loaded = false;
  private resumedAfterAuth = false;
  private refreshedUserID?: string;
  protected readonly loading = signal(true);
  protected readonly submitting = signal(false);
  protected readonly error = signal('');
  protected readonly night = signal<NightView | undefined>(undefined);
  protected readonly draftForm = new FormGroup({
    activities: new FormControl('', { nonNullable: true, validators: [Validators.required] }),
    likelihood: new FormControl('likely', { nonNullable: true, validators: [Validators.required] }),
    arrivalTime: new FormControl('', { nonNullable: true, validators: [Validators.required] }),
    note: new FormControl('', { nonNullable: true }),
  });

  ngOnInit(): void {
    void this.load();
    this.removeAuthListener = onAuthStateChanged(this.auth, (user) => {
      if (user) void this.loadAuthenticatedNight();
    });
  }

  ngOnDestroy(): void { this.removeAuthListener?.(); }

  protected async submit(): Promise<void> {
    this.draftForm.markAllAsTouched();
    if (this.draftForm.invalid) return;
    const draft = this.currentDraft();
    if (!this.auth.currentUser) {
      this.saveDraft(draft);
      await this.router.navigate(['/login'], {
        // sneat-auth reads the hash as its post-login route. The session draft
        // is keyed by that route, so the resumed submit is loss-free.
        fragment: this.router.url,
        queryParams: { reason: 'Sign in to submit your attendance — your draft is saved' },
      });
      return;
    }
    this.submitting.set(true);
    this.error.set('');
    try {
      // SneatApiService is the sole browser API boundary. Its token observer is
      // deliberately asynchronous, so make the just-restored Firebase token
      // available before issuing the authenticated POST; otherwise a redirect
      // resume can race the observer and produce a misleading local 401.
      await this.prepareAuthenticatedApi();
      const response = await firstValueFrom(
        this.api.post<NightView>('api4togd/nights/' + this.routePath(), draft),
      );
      this.night.set(response);
      this.clearDraft();
    } catch {
      this.error.set('We could not save your attendance. Your draft is still here; please try again.');
    } finally {
      this.submitting.set(false);
    }
  }

  protected cancel(): void { this.clearDraft(); this.draftForm.reset({ activities: this.night()?.activities[0] ?? '', likelihood: 'likely', arrivalTime: '', note: '' }); }

  private async load(): Promise<void> {
    this.error.set('');
    try {
      const response = await firstValueFrom(
        this.api.getAsAnonymous<NightView>('api4togd/nights/' + this.routePath()),
      );
      this.night.set(response);
      const draft = this.readDraft();
      this.draftForm.reset(draft ? {
        activities: draft.activities[0] ?? '',
        likelihood: draft.likelihood,
        arrivalTime: draft.arrivalTime,
        note: draft.note,
      } : {
        activities: response.activities[0] ?? '',
        likelihood: response.currentIntent?.likelihood ?? 'likely',
        arrivalTime: response.currentIntent?.arrivalTime ?? '',
        note: response.currentIntent?.note ?? '',
      });
    } catch {
      this.error.set('This game night could not be loaded. Check the link and try again.');
    } finally {
      this.loaded = true;
      this.loading.set(false);
      if (this.auth.currentUser) void this.loadAuthenticatedNight();
    }
  }

  // Firebase can report the restored session before the public-night GET has
  // finished. Restore the persisted controls first, then submit exactly once;
  // otherwise the auth callback would see the blank initial form and lose the
  // participant's saved intent.
  private resumeSavedDraftAfterAuth(): void {
    if (!this.loaded || this.resumedAfterAuth || !this.auth.currentUser) return;
    const draft = this.readDraft();
    if (!draft) return;
    this.draftForm.reset({
      activities: draft.activities[0] ?? '',
      likelihood: draft.likelihood,
      arrivalTime: draft.arrivalTime,
      note: draft.note,
    });
    this.resumedAfterAuth = true;
    void this.submit();
  }

  // A cold link is always rendered from the anonymous aggregate first. Once
  // Firebase has restored an account, re-read with the standard authenticated
  // client so only that visitor's own canonical intent can appear alongside
  // the aggregate. The API never returns anyone else's intent.
  private async loadAuthenticatedNight(): Promise<void> {
    const user = this.auth.currentUser;
    if (!this.loaded || !user || this.refreshedUserID === user.uid) return;
    try {
      await this.prepareAuthenticatedApi();
      const response = await firstValueFrom(
        this.api.get<NightView>('api4togd/nights/' + this.routePath()),
      );
      this.night.set(response);
      if (!this.readDraft()) {
        this.draftForm.reset({
          activities: response.activities[0] ?? '',
          likelihood: response.currentIntent?.likelihood ?? 'likely',
          arrivalTime: response.currentIntent?.arrivalTime ?? '',
          note: response.currentIntent?.note ?? '',
        });
      }
      // Latch only a completed authenticated read. A transient token/network
      // failure must leave the auth listener able to retry for this account.
      this.refreshedUserID = user.uid;
    } catch {
      // Keep the successfully loaded public view usable; a later Submit will
      // retry token preparation and show an actionable saving error if needed.
    } finally {
      this.resumeSavedDraftAfterAuth();
    }
  }

  private async prepareAuthenticatedApi(): Promise<void> {
    const user = this.auth.currentUser;
    if (!user) throw new Error('no authenticated user');
    this.api.setApiAuthToken(await user.getIdToken());
  }

  private routePath(): string {
    const spotID = encodeURIComponent(this.route.snapshot.paramMap.get('spotID') ?? '');
    const date = encodeURIComponent(this.route.snapshot.paramMap.get('date') ?? '');
    return `${spotID}/${date}`;
  }
  private storageKey(): string { return `togethered.night-draft:${this.routePath()}`; }
  private currentDraft(): Draft { const value = this.draftForm.getRawValue(); return { activities: value.activities ? [value.activities] : [], likelihood: value.likelihood, arrivalTime: value.arrivalTime, note: value.note, visibility: 'public' }; }
  private readDraft(): Draft | undefined {
    const raw = sessionStorage.getItem(this.storageKey());
    if (!raw) return undefined;
    try {
      const value: unknown = JSON.parse(raw);
      if (!value || typeof value !== 'object') throw new Error('draft is not an object');
      const draft = value as Partial<Draft>;
      if (!Array.isArray(draft.activities) ||
        !draft.activities.every((activity) => typeof activity === 'string') ||
        typeof draft.likelihood !== 'string' ||
        typeof draft.arrivalTime !== 'string' ||
        typeof draft.note !== 'string' ||
        draft.visibility !== 'public') {
        throw new Error('draft has an invalid shape');
      }
      return draft as Draft;
    }
    catch { this.clearDraft(); return undefined; }
  }
  private saveDraft(draft: Draft): void { sessionStorage.setItem(this.storageKey(), JSON.stringify(draft)); }
  private clearDraft(): void { sessionStorage.removeItem(this.storageKey()); }
}
