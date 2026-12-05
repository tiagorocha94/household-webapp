# Insurance

Built in steps ([ADR 024](../../decisions/024-insurance-module.md)). The
server part is complete: policies, payments, the CSV files, the read API, the
web pages, the real cost on the credit page, payments from the phone and the
Home warning. The phone app does not send them yet.

## Overview

The insurance module records the household's insurance policies and the
premiums paid on them, such as a life and a home policy for a mortgage, a car
policy or a personal health policy. A policy can be linked to the credit that
required it, so the credit's real cost includes its insurance. The module is
read-only through the [JSON API](../../architecture/openapi.yaml); data is
maintained in the CSV files ([csv.md](csv.md)).

## Policies

A policy contains:

- A unique name and one of five kinds: `life`, `home`, `car`, `health` or
  `other`.
- The insurer and the policy number.
- A start month and an optional end month.
- Optionally, the credit it is linked to (see below).
- Optional notes.
- A derived status: `ended` when the end month has passed, otherwise `active`.

Policies have no owner: they belong to the household, and anyone can record a
payment on any of them.

## Payments

A payment is an amount (above zero) in a month on one policy, recorded as it
happened and never generated. Several payments can share a month, for example
a monthly premium and an adjustment. A payment cannot be before the policy's
start month or after its end month.

Derived per policy: the number of payments, the total paid, and the month of
the last payment.

## Web pages

**Insurance** in the menu lists the policies, active ones first and ended ones
below, with the total paid on every policy and how many are linked to a credit.
Each policy opens on its own page with its figures, the credit it is linked to
(a link to the credit's page when the credits module runs and knows the name),
its notes and its payments, newest first.

## Link to a credit

A policy can name one credit, by the credit's name; a credit can have several
policies. Any kind of policy can be linked. The link is a plain value: this
module never reads the credits tables, and the link points at nothing when the
credits module does not run or the name is unknown. Renaming a credit means
renaming it in the policy too.

The **real cost of a credit** is described in the
[credits overview](../credits/overview.md#real-cost): its principal and
interest paid plus every payment of its linked policies, whatever the month.

## Payments from the phone

`Insurance` has the category role `insurance`. A movement in it can carry the
policy it paid as its detail, and its whole amount becomes a payment on that
policy in the movement's month ([cashflow sync](../cashflow/sync.md),
[ADR 021](../../decisions/021-details-of-money-moved.md)). One movement pays
one policy, and the month must be within the policy's months. The payment row
keeps the movement's `sync_id`, and it follows the movement's later changes of
month and amount. A movement without the detail is counted by Home as
unassigned insurance (`unassigned_insurance`).

## Access

Web sessions and device tokens can read every policy and payment
([ADRs 010](../../decisions/010-household-data-is-shared.md) and
[024](../../decisions/024-insurance-module.md)). Enrolled phones can create,
replace or remove a payment only as the detail of one of their cashflow
movements; other changes use the CSV files.

## Not covered

Renewal reminders, expected payment days, premium history across renewals and
copies of policy documents are not part of the module yet.
