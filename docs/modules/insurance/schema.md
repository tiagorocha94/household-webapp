# Insurance Module Schema

Not built yet: this page describes the agreed design
([ADR 024](../../decisions/024-insurance-module.md)). The tables will be added
by the next migration. Shared conventions:
[database.md](../../architecture/database.md).

```text
insurance_policies
  └─ insurance_payments (ON DELETE CASCADE)
```

- `insurance_policies`: `name` unique; `kind` in (`life`, `home`, `car`,
  `health`, `other`); `end_month` empty or not before `start_month`;
  `credit_name` empty or the name of a credit, kept as plain text with no
  foreign key, because modules do not depend on each other.
- `insurance_payments`: `amount_cents` positive; `movement_sync_id` empty or
  the sync ID of the cashflow movement that added it, as in the other modules.

The CSV import adds the rule the database cannot express: a payment's month is
within its policy's months.

Status, totals and the last payment month are derived, never stored.
