# Court-side attendance pilot

Run `go test ./...` and `go run ./cmd/court` in this directory, then open http://127.0.0.1:3000/court. Use fictional details only. This isolated exercise replays actions from the browser tab on a stateless Go server. There is no authentication or durable ledger. Keep it off public hosting.

1. Try RSVP alerts as Aoife and change Jamie's answer. Compare an individual reply with a crossing above seven or below eight. Notifications stay inside the example.
2. Reset and mark a player here and paid (€5), then add an eighth player. Each share falls to €4. The court costs €30 and the projected surplus is €2. The early payer needs €1 back. The demo blocks a price increase that would leave a partial payment.
3. Locking fixes commitments. The example uses a three-hour cutoff, six-player minimum and twelve places. An accepted RSVP holds a place with a €5 ceiling. Start game simulates tip-off and posts those commitments and walk-ins to an in-memory Debtus provider. Unpaid commitments remain due even for no-shows. Record collection later or return change. Undo only replays demo state.
4. In Revolut, enter a Revtag or paste a payment link. The server encodes the HTTPS link as a PNG without calling Revolut. Confirm the recipient in Revolut before saving. An uploaded QR is displayed as supplied and is not checked. Saved settings stay in this browser. Check actual receipt manually. Scanning is never proof of payment.

Before production, bind every action to authenticated membership, persist the occurrence and receipt keys transactionally, reconcile retries against Debtus, implement adjustments for partial payments, distinguish payment methods, carry realised surplus into the group's balance, and deliver opted-in alerts. The simulation makes no financial transfers or live bookings.
