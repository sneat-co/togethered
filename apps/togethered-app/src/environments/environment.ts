import { appEnvironmentConfig } from '@sneat/app';
import { IEnvironmentConfig } from '@sneat/core';

// Single environment for template — fail-safe by construction. appEnvironmentConfig
// returns this production config on every deployed domain and the Firebase
// emulator config only on localhost (decided at runtime from the hostname). No
// environment.prod.ts / fileReplacements: a mis-built or mis-deployed bundle can
// never point real users at the emulator.
//
// Reuses the shared sneat production Firebase project (sneat-eur3-1) — template
// shares auth, spaces and Firestore with the rest of the sneat ecosystem.
export const togetheredAppEnvironmentConfig: IEnvironmentConfig =
  appEnvironmentConfig({
    production: true,
    agents: {},
    firebaseConfig: {
      projectId: 'sneat-eur3-1',
      appId: '1:588648831063:web:303af7e0c5f8a7b10d6b12',
      apiKey: 'AIzaSyCeQu1WC182yD0VHrRm4nHUxVf27fY-MLQ',
      // authDomain intentionally omitted: appEnvironmentConfig uses the serving
      // origin, keeping Firebase redirect sign-in first-party. In production the
      // togethered.app Worker transparently proxies /__/auth/* to Firebase
      // Hosting, as Firebase requires for this custom-domain design. The release
      // prerequisites are three distinct console entries:
      // - Firebase Auth Authorized Domains: togethered.app (bare hostname)
      // - Google OAuth Authorized JavaScript origins: https://togethered.app
      // - Google OAuth Authorized redirect URIs:
      //   https://togethered.app/__/auth/handler
      messagingSenderId: '588648831063',
      measurementId: 'G-TYBDTV738R',
    },
    // Full-page redirect sign-in is the robust default for a freshly-deployed
    // domain. BaseAppComponent completes it via getRedirectResult().
    signInMethod: 'redirect',
  });
