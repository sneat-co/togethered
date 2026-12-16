import { sneatAuthGuard } from '@sneat/auth-core';
import { Route } from '@angular/router';
import {
  togetheredRoutes,
  TogetheredSpaceMenuComponent,
} from '@sneat/extension-togethered-shared';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, togethered-only space shell. It provides SpaceComponentBaseParams (which
// resolves the active space from the :spaceType/:spaceID route params) to all
// children, then mounts ONLY the template routes — unlike sneat-app's
// @sneat/space-pages, which bundles every extension. This keeps template.app
// decoupled while reusing the published @sneat/space-components context wiring.
export const togetheredSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        // togethered-specific side menu (space selector + the space's lists) instead
        // of the generic SpaceMenuComponent, which hardcodes every sneat-app
        // extension (Assets, Budget, Contacts, …) — none of which exist here.
        path: '',
        component: TogetheredSpaceMenuComponent,
        outlet: 'menu',
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'lists',
      },
      {
        path: 'activities',
        canActivate: [sneatAuthGuard],
        loadComponent: () =>
          import('./activities.page').then((m) => m.ActivitiesPage),
      },
      ...togetheredRoutes,
    ],
  },
];
