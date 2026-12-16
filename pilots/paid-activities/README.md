# Paid group activities · Caherconlish pilot

## Scope and flow

NoticeBoard group → choose the proposed Tuesday and number of Yes votes → ToGethered quote → share an estimate on WhatsApp → confirm offline totals → view history, correct or export → next week. No card, payout, messaging bot or financial write. The calculator also works directly for a one-off social gathering. The operating assumption is one nominated organiser and one browser per group. No linked bank account, money movement, cross-device sync or official record is implied.

The [opportunity](../../spec/ideas/paid-group-activities.md) records the trial and stop criteria. Sessions reflect user-supplied rates, not venue availability. The pilot uses 21:00–22:00 Europe/Dublin, €30 for one hour, €4 minimum each. Poll size is entered manually because the existing [public night implementation](../../backend/api4togd/public_night.go) includes Likely and Maybe in its public count. Existing [shared game nights](../../spec/features/togethered-shared-game-night/README.md) require sign-in for SetIntent. Never use public spot-day presence to allocate money. The calculator has no authority to make a booking or admit a player.

## Ownership and reuse

| Owner | Production record and boundary |
|---|---|
| Spaceus / Contactus | Group and centre are independent Spaces. Group membership controls who can close sessions. Contacts identify the payer, collector, participant or authorised group counterparty. |
| NoticeBoard.cc | Approved listing, event discovery and centre links. Consume the versioned ToGethered quote function with integrity pinning. Send public terms and date only. No accounting or attendance writes. |
| Calendarius / Assetus / Bookius | Series and dated occurrence, resource availability and admission. Reuse RegularScheduleStore and OccurrenceExpander. Recheck the arena reservation independently of a participant’s place. |
| ToGethered / RSVP.express | Coordination and preferred activity. Give hosted sport one reply per person per occurrence via the existing event invitation. Player Yes is eligible for the quote, subject to confirmed admission. A sign-in draft can remain anonymous until submit. |
| Splitus | Allocate the actual shared expense to verified contacts, one versioned bill per occurrence. Use the existing bill application and posting worker. Keep the approved group contribution separate from the venue invoice. |
| Debtus | Authoritative open obligations, receipts, repayments and net contact balances. A player owing €5 and an organiser holding €5 for the group are different facts. Never add either twice. |
| Paymentus | Provider integration, refunds, settlement and any stored spendable value. No product-owned wallet. No Paymentus call is required to calculate a price. |

### Why cash and debt must be separated

With seven players, €35 is expected. If six pay €5, the group can cover €30 hire, cash remaining is €0 and the unpaid €5 is a potential receivable. It becomes a Debtus obligation only with identified parties, approved terms and a confirmed liability. A subsequent €5 receipt clears that obligation and leaves €5 in custody. No reminder should disclose debt in a group chat. The organiser can correct the observed cash figure here. The pilot deliberately does not infer a debtor or issue an IOU.

When signed in, resolve Space, recorder and contact IDs on the server. Use the [Splitus v1 request](https://github.com/sneat-co/sneat-ext-contracts/blob/main/libs/splitus/src/dto/bill-v1.ts) with exact decimal strings, a stable bill ID and paid and owed allocations that each sum to actual cost. Never put €35 on a €30 invoice. Record agreed contributions separately with a verified group counterparty. A group Space ID is not a contact ID. [Splitus](https://github.com/sneat-co/splitus/blob/main/backend/README.md) already reconciles revisions through [Debtus SourceObligations](https://github.com/sneat-co/sneat-ext-contracts/blob/main/debtus/contract4debtus/source_obligations.go). Respect source authority and wait for applied status. No direct writes to their collections. Do not retry a different allocation under the original operation key. Project authorised balances from Debtus as Budgetus does. Never combine pending IOUs and collected funds into spendable cash.

The device-only worksheet stores observed headcount, collected, cost, date and time keyed by group name and local session start. Reopening the same key replaces those observations. No mutable balance is stored. Changing the group name or session time changes the key. Use one consistent name. Untrusted links are editable estimates. Only a deliberate confirmation writes a local observation. Clearing storage loses history. An export is a report, not a backup that can be imported. Any platform-managed funds must follow the [Paymentus rule](https://github.com/sneat-co/backstage/blob/main/spec/rules/money-belongs-to-paymentus/README.md). Paymentus wallet support for group Space custody needs to be established before offering digital balances.

## Acceptance checks

Run `node landings/src/tools/activity-cost.test.mjs`. For the browser pilot, start from the unlisted NoticeBoard Social Basketball page. Do not use real member details.

1. For 0 participants show no share. With 6, 7, 8 and 10 expect €5, €5, €4 and €4. Totals less €30 are €0, €5, €2 and €10. Changing the estimate must not change closed history.
2. With 10 Yes, capacity 8, exclude two and display waiting count. Below minimum, disable close. This is a count only. FIFO admission belongs to the booking service. Fixed €3 with six players shows a €12 shortfall. No inferred cancellation charges.
3. Close seven at €35 collected and €30 spent. Confirm twice, still €5. Next week starts with zero replies. Close eight at €32. Balance €7 after reload. Correct week one to €33. Balance €5. Switch group names and verify isolation. A stale correction from a second tab must fail.
4. Open a shared quote in a separate browser. Verify the same numbers, no names or cash history, and zero local balance. Cash-summary sharing is a separate explicit action. Verify no payment network request, automatic WhatsApp send or live booking.
5. Pre-production gates for the connected version include role checks, audit-preserving amendments, duplicate replay, test-provider reconciliation, over-capacity races, venue cancellation and payout failure. The worksheet cannot serve those functions.

## Later phases, outside this MVP

- **Messaging** — share ordinary links now. Never inspect a WhatsApp group. Use channel-neutral events keyed by occurrence, recipient, purpose and revision. With explicit private opt-in, route reminders via the official WhatsApp Business Platform, approved templates outside the customer-service window, immediate opt-out and quiet hours. Recheck status before delivery. A Telegram bot or Mini App can deep-link to the same web session. See [policy](https://business.whatsapp.com/policy).
- **Cost** — [Stripe Ireland](https://stripe.com/ie/pricing) lists 1.5% + €0.25 for standard EEA cards. Eight €4 charges cost about €2.48, leaving €29.52. A single €30 payment costs about €0.70. Rounding surplus must never be assumed sufficient for fees. [Connect pricing](https://stripe.com/ie/connect/pricing) varies with model. Platform-controlled pricing can add €2 per active account per month plus 0.25% + €0.10 per payout. Confirm account-specific rates, wallet eligibility, tax and disputes before launch.
- **Recipient** — for venue-only fees evaluate [direct charges](https://docs.stripe.com/connect/direct-charges) to an onboarded centre with hosted KYC/KYB and confirmed charge and payout capabilities. A direct €35 charge credits the centre, so it cannot silently implement a €30 venue payment plus €5 group surplus. Resolve group beneficiary, custody, fee bearer, negative balances and regulatory treatment with the provider and Irish counsel first. Do not route group cash through personal accounts by default.
- **Controls** — use the existing Paymentus provider handler and reconciled, idempotent movements. Agree a price cap, headcount lock and cancellation deadline before authorisation. Release holds below quorum, return funds on venue cancellation, define late cancellation and replacement rules, reconcile [refunds](https://docs.stripe.com/refunds), transfer reversals, disputes, failed payouts and retained processing fees. Distinguish paid, pending payout and settled. Card, Apple Pay and Google Pay via hosted checkout are future work only. Minimise personal data, define retention and make financial details role-scoped.
