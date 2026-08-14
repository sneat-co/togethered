---
format: https://specscore.md/feature-specification
status: Implementing
---

# Feature: ToGethered shared game night

> [SpecScore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-shared-game-night?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-shared-game-night?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-shared-game-night?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-shared-game-night?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

A channel-neutral public game-night link with authenticated attendance submission.

## Problem

An organiser can create a venue in ToGetheredBot, but the resulting plan is
confined to that channel. People in another chat cannot cold-open one stable
night, see the public attendance signal, and record their own intent through
the canonical backend.

## Behavior

The organiser completes `/new_spot`, explicitly chooses a Tonight or Tomorrow
link in the venue's timezone, and can paste that stable
`https://togethered.app/nights/{spotID}/{date}` URL into any channel. A cold
visitor reads the public spot-day through the Togethered API, fills a local
draft without an account, then signs in at submit. The draft is retained across
the auth redirect and the canonical `SetIntent` command commits it; existing
delayed spot-day/follower fanout observes that same intent.

Only explicitly `public` affirmative intents contribute to the public aggregate.
No attendee names, notes, circle intents, or follower-only intents are exposed
by the capability link.

## Acceptance Criteria

- A venue-local Tonight/Tomorrow choice produces stable public URLs across
  Telegram, WhatsApp, Discord, and a direct browser visit.
- A cold public URL displays its venue, date, activities, and public affirmative
  attendance aggregate without requiring sign-in.
- The participant can draft an intent anonymously; Submit sends them through
  sign-in, preserves the draft, and returns them to the same URL with their own
  canonical intent confirmed.
- The backend rejects anonymous writes and non-public web submissions, resolves
  arrival wall-clock time in the spot timezone, and reuses the existing intent
  scheduling/fanout path.
- Circle, spot-follower, and public-negative intents never increase the public
  count or disclose identity data.

## Open Questions

1. Explicit owner approval is required before the frontend sends attendance
   drafts (arrival time and optional note) to `https://api.sneat.cloud/v0/` via
   the authenticated Sneat API client. The API and bot seams can be prepared,
   but that egress wiring remains paused until approved.
2. Explicit owner approval is required before the existing `togethered-app`
   Cloudflare Worker is cut over from landing-only deployment to the combined
   Astro landing plus root-mounted Angular application. That change alters the
   production Worker router and main-push deployment behavior, so it remains
   paused even though the proven assembly pattern is identified.

---
*This document follows the https://specscore.md/feature-specification*
