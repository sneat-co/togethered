import { SNEAT_FIREBASE_AUTH } from '@sneat/core';
import { Component, inject, signal, OnInit } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import {
  ActivatedRoute,
  Router,
  RouterLink,
  NavigationEnd,
} from '@angular/router';
import { IonContent } from '@ionic/angular/ion-content';
import { IonHeader } from '@ionic/angular/ion-header';
import { IonToolbar } from '@ionic/angular/ion-toolbar';
import { IonTitle } from '@ionic/angular/ion-title';
import { IonMenuButton } from '@ionic/angular/ion-menu-button';
import { SneatApiService } from '@sneat/api';
import { firstValueFrom, filter } from 'rxjs';

interface Game {
  ID: string;
  Title: string;
  Location: string;
  Date: string;
  Time: string;
  Zone: string;
  Minutes: number;
  Weekly: boolean;
  Version: number;
}
interface Watch {
  Replies: boolean;
  People: string[];
  Answers: string[];
  Above: number | null;
  Below: number | null;
}
interface View {
  Me: string;
  Status: string;
  Link: string;
  QR: string;
  Open: boolean;
  Admin: boolean;
  Organizer: boolean;
  Balance: number;
  People: Record<string, string>;
  States: Record<string, string>;
  Events: Game[];
  Event: Game | null;
  Date: string;
  Start: string;
  Cutoff: string;
  Policy: typeof defaults;
  Price: number;
  Limit: number;
  Players: string[];
  Queue: string[];
  Committed: string[];
  Replies: Record<string, string>;
  Alerts: { Kind: string; Subject: string; Answer: string; Count: number }[];
  Watch: Watch;
  Started: boolean;
  Locked: boolean;
  Cancelled: boolean;
  Pending: boolean;
  Here: Record<string, boolean>;
  Paid: Record<string, string>;
}
const defaults = {
  Cost: 30,
  Floor: 4,
  Fixed: 0,
  Minimum: 6,
  Capacity: 12,
  Hours: 3,
};
@Component({
  selector: 'togethered-activities',
  imports: [
    FormsModule,
    RouterLink,
    IonContent,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonMenuButton,
  ],
  templateUrl: './activities.page.html',
  styleUrl: './activities.page.scss',
})
export class ActivitiesPage implements OnInit {
  private readonly api = inject(SneatApiService);
  private readonly auth = inject(SNEAT_FIREBASE_AUTH);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  readonly data = signal<View | null>(null);
  readonly busy = signal(false);
  readonly message = signal('');
  private generation = 0;
  private request = crypto.randomUUID();
  policy = { ...defaults };
  title = '';
  place = '';
  date = '';
  time = '21:00';
  minutes = 60;
  weekly = true;
  zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  link = '';
  walk = '';
  person = '';
  answer = '';
  above: number | null = null;
  below: number | null = null;
  editTitle = '';
  editLocation = '';
  method = 'cash';
  constructor() {
    this.router.events
      .pipe(
        filter((e) => e instanceof NavigationEnd),
        takeUntilDestroyed(),
      )
      .subscribe(() => {
        this.data.set(null);
        void this.run('view');
      });
  }
  ngOnInit() {
    void this.run('view');
  }
  euro(c: number) {
    return (
      '€' + (c / 100).toLocaleString('en-IE', { maximumFractionDigits: 2 })
    );
  }
  ids(v: View) {
    return Object.keys(v.People || {});
  }
  members(v: View) {
    return this.ids(v).filter((k) => v.States[k] === 'member');
  }
  available(v: View) {
    return this.members(v).filter((id) => !v.Players.includes(id));
  }
  collected(v: View) {
    return Object.keys(v.Paid).length * v.Price;
  }
  outstanding(v: View) {
    return (
      v.Committed.filter((id) => id !== v.Me && !v.Paid[id]).length * v.Price
    );
  }
  roster(v: View) {
    return Array.from(new Set([...v.Players, ...v.Committed]));
  }
  display(iso: string, zone: string) {
    return new Date(iso).toLocaleString('en-IE', {
      timeZone: zone,
      weekday: 'short',
      day: 'numeric',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
    });
  }
  shift(date: string, days: number) {
    const d = new Date(date + 'T12:00Z');
    d.setUTCDate(d.getUTCDate() + days);
    return d.toISOString().slice(0, 10);
  }
  next(e: Game) {
    if (!e.Weekly) return e.Date;
    const today = new Date().toLocaleDateString('sv-SE', { timeZone: e.Zone });
    return this.shift(
      e.Date,
      7 *
        Math.max(
          0,
          Math.ceil((Date.parse(today) - Date.parse(e.Date)) / 604800000),
        ),
    );
  }
  async run(Action: string, fields: Record<string, unknown> = {}) {
    const generation = ++this.generation;
    this.busy.set(true);
    this.message.set('');
    const params = this.route.snapshot.queryParamMap;
    const Space = this.route.snapshot.pathFromRoot
      .map((p) => p.paramMap.get('spaceID'))
      .find(Boolean);
    const Event = params.get('event') || '',
      Date = params.get('date') || '';
    try {
      const user = this.auth.currentUser;
      if (!user) throw new Error('Sign in required');
      const token = await user.getIdToken();
      if (generation !== this.generation || user !== this.auth.currentUser)
        return;
      this.api.setApiAuthToken(token);
      const v = await firstValueFrom(
        this.api.post<View>('api4togd/activities', {
          Space,
          Event,
          Date,
          Action,
          ...fields,
        }),
      );
      if (generation !== this.generation) return;
      if (Action === 'create' && v.Event) {
        this.request = crypto.randomUUID();
        await this.router.navigate([], {
          relativeTo: this.route,
          queryParams: { event: v.Event.ID, date: v.Date },
          replaceUrl: true,
        });
        return;
      }
      if (
        ['join', 'access', 'invite', 'approve', 'decline', 'link'].includes(
          Action,
        )
      ) {
        await this.run('view');
        return;
      }
      v.Players ??= [];
      v.Committed ??= [];
      v.Queue ??= [];
      v.Here ??= {};
      v.Paid ??= {};
      v.Replies ??= {};
      this.data.set(v);
      this.link = v.Link;
      this.walk = '';
      this.editTitle = v.Event?.Title || '';
      this.editLocation = v.Event?.Location || '';
      this.person = v.Watch.Replies ? v.Watch.People?.[0] || '*' : '';
      this.answer = v.Watch.Answers?.[0] || '';
      this.above = v.Watch.Above;
      this.below = v.Watch.Below;
      if (Action !== 'view') this.message.set('Saved');
    } catch {
      if (generation === this.generation) {
        this.data.set(null);
        this.message.set(
          'Could not confirm the update. Refresh to check access, the event time and current roster before retrying.',
        );
      }
    } finally {
      if (generation === this.generation) this.busy.set(false);
    }
  }
  create() {
    const d = new Date(this.date + 'T' + this.time);
    const off = -d.getTimezoneOffset();
    const pad = (v: number) => String(Math.abs(v)).padStart(2, '0');
    const UTCOffset =
      (off < 0 ? '-' : '+') + pad(Math.trunc(off / 60)) + ':' + pad(off % 60);
    const p = this.policy;
    void this.run('create', {
      RequestID: this.request,
      Weekly: this.weekly,
      Spec: {
        Title: this.title.trim(),
        Location: this.place.trim(),
        Date: this.date,
        Time: this.time,
        TimeZone: this.zone,
        UTCOffset,
        DurationMinutes: this.minutes,
      },
      Policy: {
        ...p,
        Cost: Math.round(100 * p.Cost),
        Floor: Math.round(100 * p.Floor),
        Fixed: Math.round(100 * p.Fixed),
      },
    });
  }
  edit(e: Game) {
    void this.run('edit', {
      RequestID: crypto.randomUUID(),
      Version: e.Version,
      Spec: {
        Title: this.editTitle.trim(),
        Location: this.editLocation.trim(),
      },
    });
  }
  watch() {
    void this.run('watch', {
      Watch: {
        Replies: !!this.person,
        People: this.person && this.person !== '*' ? [this.person] : [],
        Answers: this.answer ? [this.answer] : [],
        Above: this.above,
        Below: this.below,
      },
    });
  }
  confirm(action: string, prompt: string) {
    if (window.confirm(prompt)) void this.run(action);
  }
  async readQR(input: HTMLInputElement) {
    const file = input.files?.[0];
    if (!file) return;
    input.value = '';
    try {
      if (file.size > 5_000_000) throw new Error();
      const image = await createImageBitmap(file);
      const canvas = document.createElement('canvas');
      const scale = Math.min(1, 1400 / Math.max(image.width, image.height));
      canvas.width = image.width * scale;
      canvas.height = image.height * scale;
      const ctx = canvas.getContext('2d');
      if (!ctx) throw new Error();
      ctx.drawImage(image, 0, 0, canvas.width, canvas.height);
      image.close();
      const pixels = ctx.getImageData(0, 0, canvas.width, canvas.height);
      const { default: decode } = await import('jsqr');
      const result = decode(pixels.data, pixels.width, pixels.height);
      if (
        !result ||
        !/^https:\/\/(revolut\.me|(www\.)?revolut\.com)\//i.test(result.data)
      )
        throw new Error();
      this.link = result.data;
      this.message.set('Check the decoded link before saving.');
    } catch {
      this.message.set(
        'Use a clear Revolut QR image under 5 MB or paste the link.',
      );
    }
  }
  share() {
    return 'https://wa.me/?text=' + encodeURIComponent(location.href);
  }
}
