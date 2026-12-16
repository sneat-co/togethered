# Space activities

Open **Group activities** in the ToGethered Space menu. The route is
`/space/:spaceType/:spaceID/activities`. A shared link includes the event ID
and local date. The app requires sign-in and current membership of a
ToGethered-enabled Space with a linked Contactus contact.

Each Space has one participation group. Owners and admins can organise. Closed
is the default. Members can request approval or accept a targeted invitation.
Open allows immediate self-enrolment within that Space. Changing the setting
retains existing members. This does not grant Space access or override the
Space's own calendar visibility.

## Basketball exercise

1. Set the device timezone to Europe/Dublin. Create Social basketball for
   Tuesday 21:00, 60 minutes, weekly, €30 venue cost, €4 floor, 6–12 players,
   fixed fee zero, three hours before lock. These are editable defaults.
2. Share the dated URL on WhatsApp. Each member responds for themselves.
   Yes accepts the displayed ceiling. Maybe and the waiting list are free.
   A withdrawal before lock promotes the next person. After lock a withdrawal
   releases the seat but keeps the commitment. Cancelling participation for
   the whole date before start releases all commitments.
3. With seven commitments the share is €5. Add an eighth consenting member as
   a walk-in and check €4 each. The creating organiser starts the session at
   or after the scheduled time. The server requires minimum turnout and freezes
   the roster. A collector playing counts towards the cost without a self-debt.
4. Check in without payment, or select cash or Revolut and confirm receipt
   with one tap. A Revtag, payment link or locally decoded screenshot supplies
   the group QR. Verify receipt independently. No funds are transferred.
5. Check €2 credited once all debts are settled. Retry a pending sync.
   The balance is the net of fully collected sessions assuming the venue cost
   was incurred. It is not proof of venue payment or a stored money balance.

## Ownership and operational limits

- The authenticated POST endpoint is `/v0/api4togd/activities`. Sneat-Go
  binds Firebase, Core membership, Contactus, Calendarius and Debtus.
- Calendarius owns one-off events and the weekly parent with its dated
  anchor. The Event contract forbids concrete times on a recurring parent.
  ToGethered derives weekly local dates from the anchor. It edits title and
  venue on that anchor. Date cancellation closes participation locally.
  It does not book the court or cancel a venue booking.
- The ToGethered facade serialises group and dated occurrence records under
  `spaces/{spaceID}/ext/togethered/activityState`. Check deployment rules
  prevent direct client access to these private aggregates. Schedule creation
  and policy attachment span two services. Retry with the same request ID
  on failure. Review orphan events after an interrupted create.
- Debtus owns obligations and repayments. The occurrence stores immutable
  source keys, payment evidence and confirmations. Delivery is attempted
  after commit and can be retried by the organiser. There is no background
  retry worker. Corrections after posting require separate reconciliation.
- Alerts are displayed on refresh for the selected date, capped at twelve per
  person. No bot delivery. Only the organiser sees the collection checklist.
- Before enabling for a real group, verify signed-in access and denial,
  calendar visibility, storage rules, payment recipient and reconciliation
  using a test Space. No live data is needed for the automated tests.

## Rollout

The [Sneat-Go host change](https://github.com/sneat-co/sneat-go/pull/1599)
registers `POST /v0/api4togd/activities`. Keep the backend commit reachable
until the host references its released module version. Verify that a signed-out
request returns 401 and an unauthorised Space member cannot read private
participation details. The front end requires the host endpoint for all writes.
