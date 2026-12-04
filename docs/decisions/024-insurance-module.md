# 024 Insurance is its own module, linked to movements and credits

Status: accepted, not built yet (built in steps, see Consequences)

Context: insurance premiums are paid as cashflow movements in the `Insurance`
category, but nothing records which policy a payment was for. Several credits
require insurance: a mortgage needs a life policy and a home policy, and a car
credit usually needs a fuller car policy than the car would otherwise have.
What a credit really costs is therefore more than its principal and interest,
and the credits module cannot show it. Home already notes that "a cashflow
instalment often includes insurance and fees that a credit payment does not"
([ADR 016](016-home-says-what-needs-a-look.md)). Insurance also exists without
any credit, such as a personal health policy.

Decision:
- **A new module, `insurance`, with its own tables and CSV files**, read only
  through the API and switchable in `modules` like the others. It is not part
  of credits, because a policy does not need a credit.
- **A policy** has a unique name, a kind (`life`, `home`, `car`, `health` or
  `other`), the insurer, the policy number, a start month, an optional end
  month and notes. Policies are shared by the household: they have no owner,
  so anyone can record a payment, as with credits.
- **A payment** is an amount in a month on one policy. Payments are actual
  transactions and are never generated. Several payments can share a month.
- **A policy can name one credit, or none.** A credit can have several
  policies. The link is a plain column holding the credit's name, like the
  `movement` columns that hold a sync ID: the insurance module never imports
  the credits module, and the link points at nothing when credits does not run.
  Any kind of policy can be linked.
- **The real cost of a credit** is its principal paid, its interest paid and
  every payment of the policies linked to it. The whole premium counts, also
  before the credit started or after it is paid off: a policy is linked because
  the credit required it, and keeping the rule simple is worth more than a
  closer split. The figure is put together by the page that shows the credit,
  from the credits read and the insurance read; neither module computes the
  other's part. Without the insurance module the page shows the credit as today.
- **A movement can carry the policy it paid** ([ADR 021](021-details-of-money-moved.md)).
  `Insurance` gets the new category role `insurance`. A movement in a category
  with that role can name one policy, and the whole amount becomes a payment
  on it in the movement's month. One movement pays one policy; separate debits
  are separate movements. The detail is optional; without it the movement is
  marked Details missing like the other roles.
- **Recurring movements keep their policy.** Each recurring insurance movement
  on the phone names the policy it pays, so every policy gets its own.
- **The phone lists every policy** when one is picked, since none has an owner.
- **Home warns about unassigned insurance** for the current month and the two
  before, the same rule as savings, investments and goals: insurance-role
  expenses minus the payments recorded for the month.
- **Devices read the insurance routes** with their token, as for credits
  ([ADR 022](022-devices-read-savings-investments-credits.md)). Every person
  already reads all of it in the browser ([ADR 010](010-household-data-is-shared.md)).
- **Out of scope for now:** renewal reminders, expected payment days and an
  overdue warning, premium history across renewals, and copies of policy
  documents. Each can be added later when a need shows.

Consequences: the sync protocol gains an optional `insurance` detail. It does
not break an older phone, which never sends it, so `syncApi` stays 1; an older
phone's insurance movements are counted as unassigned until it is updated.
Renaming a credit in the CSV files breaks the link until the policy is renamed
too. The work is done in this order, each step one pull request: this record
and the module pages; the module's tables, CSV files, read API and web pages;
the credit link and the real cost on the credit page; the movement detail, the
`insurance` role and the Home warning; then the phone, which reads policies,
offers them on its forms and shows the real cost of its credits.
