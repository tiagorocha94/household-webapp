# Insurance CSV Files

Not built yet: this page describes the agreed design
([ADR 024](../../decisions/024-insurance-module.md)).

Generic seed, export and sync behavior is in
[csv-seed.md](../../architecture/csv-seed.md). The payments file identifies a
policy by its name. Money fields contain raw integer cents.

## insurance_policies.csv

| Column        | Description                                                  |
|---------------|--------------------------------------------------------------|
| name          | Policy name (unique)                                         |
| kind          | `life`, `home`, `car`, `health` or `other`                   |
| insurer       | The insurance company                                        |
| policy_number | The insurer's policy number                                  |
| start_month   | First month of the policy (YYYY-MM)                          |
| end_month     | Optional last month (YYYY-MM), not before `start_month`      |
| credit        | Optional: the name of the credit in `credit_contracts.csv` that required this policy; a plain link, not checked against the credits files |
| notes         | Optional notes                                               |

## insurance_payments.csv

| Column       | Description                                                   |
|--------------|---------------------------------------------------------------|
| policy       | Policy name                                                   |
| month        | Payment month (YYYY-MM)                                       |
| amount_cents | Amount paid, positive, in raw integer cents                   |
| description  | Optional description                                          |
| movement     | Optional: the `sync_id` of the cashflow movement this row was added with ([ADR 021](../../decisions/021-details-of-money-moved.md)); empty for rows typed by hand |

## Import behavior

The import mirrors each file (see [csv-seed.md](../../architecture/csv-seed.md)).
Both files are applied in one transaction.

- **Policies**: upserted by name, updated only when a column changed; policies
  not in the file are removed, with their payments. Status is not in the CSV.
- **Payments**: for each policy, replaced only when its rows differ from the
  database. A policy with no rows in the file ends up with no payments.
- An unknown kind, a month that is not `YYYY-MM`, an end month before the start
  month, a repeated policy name, an unknown policy, an amount that is zero,
  negative or not an integer, or a payment outside the policy's months rejects
  the import with the row number.

A file containing only a header clears its table. After a phone adds or
changes a payment, `insurance_payments.csv` is rewritten from the database
with the same "behind" handling as the other modules' files.
