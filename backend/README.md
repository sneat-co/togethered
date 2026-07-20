# togethered backend

Go domain module for ToGethered. Module path: `github.com/sneat-co/togethered/backend`
(the module is rooted here in `backend/`, not at the repo root — same shape as
`eventius/backend`).

Built to the org standard
[`sneat-specs/standards/extension-backend-architecture.md`](https://github.com/sneat-co/sneat-specs).
The domain/application packages expose small ports and do not import concrete
platform or sibling-extension implementations. Concrete non-bot adapters are
isolated in `integration4togd`; bot delivery is in
`sneat-bots/extensions/togethered`. `sneat-go` only binds their final host
callbacks and registrations.

## Packages

| Package | What it is |
|---|---|
| `const4togd` | Extension ID, command codes, analytics event names (plain strings) |
| `models4togd` | DBOs + dalgo key builders (spot-space storage layout) |
| `visibility4togd` | Identity-level resolver (visibility-and-identity §2.3) |
| `facade4togd` | Application commands — the only writers. `Facade` struct carries the injected `dal.DB` + ports |
| `delayed4togd` | Notification decision logic (materiality, weekday filter, fan-out targeting) behind the `NotificationSender` port |
| `delayer4togd` | Queue handles and enqueue helpers; handlers are registered by bot delivery at composition time |
| `integration4togd` | Concrete Sneat platform and sibling-extension adapters, facade construction, and the recurring-activity sweep |

## Ports and composition

- `facade4togd.UserBriefProvider` — user display name + IANA timezone; implemented in `integration4togd`.
- `facade4togd.EdgeWriter` — co-attendee relationship-graph edge writes
  (the co-presence *rule* lives here; only write mechanics cross the port).
- `facade4togd.SpotSpaceEnsurer` — create-if-absent the `SpaceTypeSpot` space
  (`spot~{spotID}`) that spot-scoped records live under.
- `facade4togd.IntentScheduler` — enqueue delayed intent-created/changed
  processing (queue mechanics are host-side; the decision logic is here in
  `delayed4togd`).
- `delayed4togd.NotificationSender` — deliver a user notification request. `integration4togd` maps the domain request to a host-neutral callback; `sneat-go` supplies the final notificator binding.

The only executable composition for Togethered is
`sneat-go/pkg/modules/togethered/module.go`. It configures the notification and
Debtus-payment callbacks and registers bot profiles/delayed handlers. No
Togethered business, persistence, command, or presentation logic belongs there.

Calendarius/regular-activities integration is a future port — see
`facade4togd/ports.go`.

## Storage layout (greenfield spot-space cutover)

Spot-scoped records live inside the spot's own space:

```
spaces/spot~{spotID}/ext/togethered              ← the spot DBO (module doc)
spaces/spot~{spotID}/ext/togethered/days/{date}  ← spot-days
spaces/spot~{spotID}/ext/togethered/intents/{id} ← intents
spaces/spot~{spotID}/ext/togethered/subscriptions/{id} ← spot subscriptions
users/{userID}/ext/togethered                    ← UserTogethered (unchanged)
users/{userID}/ext/togethered/subscriptions/{id} ← user-follow subscriptions
ext/togethered/spotCodes/{slug}                  ← global slug→spotID registry
```

## Build & test

```bash
go build ./...
go vet ./...
go test ./...
```
