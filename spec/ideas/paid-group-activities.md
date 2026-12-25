---
format: https://specscore.org/idea-specification
status: Draft
---

# Idea: group activity costs from a WhatsApp poll

**Status:** Draft
**Owner:** alex
**Date:** 2026-12-16

## Problem Statement

Caherconlish Social Basketball hires a court for an hour on Tuesdays at 21:00. A WhatsApp poll tells the organiser who can come. Someone still has to work out the cost, explain rounding, and remember the group's cash left over from previous weeks. The price is €30 per session with a €4 minimum each. The location and price come from the pilot brief. No reservation is implied.

## Recommended Direction

Keep the poll. One organiser enters the number who can play and gets a whole-euro quote with the exact surplus. Send a dated breakdown to the same conversation. After the game, confirm the actual total collected and hire paid. The group balance is the net of closed sessions, starting at zero. Only the organiser's browser keeps these figures in the pilot. They describe cash held offline and cannot fund any purchase or withdrawal.

## Alternatives Considered

The [graveyard](https://github.com/sneat-co/backstage/tree/main/docs/graveyard) explains the risk. Top7for.me required leaving a working group conversation for little immediate benefit. MyTop7.team required identity and participation before demonstrating value. Here only the organiser opens the calculator. Players immediately see the amount due and why. A pinned spreadsheet remains a strong substitute.

## MVP Scope

One or repeated dated sessions, fixed or shared costs, minimum fee, optional limits, transparent rounding, shareable snapshots and browser-local confirmed history. No card payment, digital wallet, automatic collection, WhatsApp scraping, new attendance database or booking writes.

## Key Assumptions to Validate

Try two Tuesdays with the existing poll. Time the quote and closing steps. Proceed to connected attendance if the organiser shares both quotes in under a minute each, both closes reconcile and nobody needs an installation. If the second use needs prompting or a second spreadsheet, interview the organiser before expanding. No participant trial has been claimed.

## Open Questions

Who is authorised to close a group session in production? What is the approved use of surplus? Which cancellations count towards cost? Never spend the surplus automatically.

---
*This document follows the https://specscore.org/idea-specification*
