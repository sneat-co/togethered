# togethered backend

Go domain module for ToGethered. Module path: `github.com/sneat-co/togethered/backend`
(the module is rooted here in `backend/`, not at the repo root — same shape as
`eventius/backend`).

Built to the org standard
[`sneat-specs/standards/extension-backend-architecture.md`](https://github.com/sneat-co/sneat-specs):
the module depends on `dal-go/dalgo` (plus small generic utility libraries) and
imports **no** `sneat-go-core`, `sneat-core-modules`, or other extensions'
backends. Platform needs are expressed as **ports** (small interfaces defined
here); the adapters live in the host composition root (`sneat-go`).

## Packages

| Package | What it is |
|---|---|
| `const4togd` | Extension ID, command codes, analytics event names (plain strings) |
| `models4togd` | DBOs + dalgo key builders (spot-space storage layout) |
| `visibility4togd` | Identity-level resolver (visibility-and-identity §2.3) |
| `facade4togd` | Application commands — the only writers. `Facade` struct carries the injected `dal.DB` + ports |
| `delayed4togd` | Notification decision logic (materiality, weekday filter, fan-out targeting) behind the `NotificationSender` port |

## Ports (implemented by sneat-go adapters)

- `facade4togd.UserBriefProvider` — user display name + IANA timezone.
- `facade4togd.EdgeWriter` — co-attendee relationship-graph edge writes
  (the co-presence *rule* lives here; only write mechanics cross the port).
- `facade4togd.SpotSpaceEnsurer` — create-if-absent the `SpaceTypeSpot` space
  (`spot~{spotID}`) that spot-scoped records live under.
- `facade4togd.IntentScheduler` — enqueue delayed intent-created/changed
  processing (queue mechanics are host-side; the decision logic is here in
  `delayed4togd`).
- `delayed4togd.NotificationSender` — deliver a user notification request.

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
