# Changelog

User-facing changes only. Describes what users can see and do in the application. Internal implementation details, tooling and refactors do not belong here. See [changelog guidelines](docs/development/changelog-guidelines.md).

## [Unreleased]

### Cashflow
- A movement can carry up to **3 tags** (for example `holiday` or `kids`), set from the phone app and shown in the **Tags** column of the movements table, which can be sorted. Tags are stored in lowercase. The movements CSV gets an optional seventh column, `tags`, with the tags joined by `|`; the server adds it itself on the next start and a file without it still loads (see [Cashflow CSV files](docs/modules/cashflow/csv.md)). `GET /api/v1/info` lists `features: ["tags"]`, so **update the server before the phones**.
- **By tag**, a link on the Cashflow page, shows the expenses of each tag for all time or for one year, and opens each tag to its split by category. Only expenses count, and a movement with several tags counts in each of them, so the totals overlap. `GET /api/v1/cashflow/tags` returns the same data.

## [v0.4.0] - 2026-12-19

A new insurance module with policies and premiums, a credit's real cost, an accumulated balance on the cashflow chart and pie charts on the net worth page.

### Overview and menu
- Investments now sit right below Savings in the menu, and the Overview shows Net worth, Goals, Savings, Investments and Credits in the same order as the menu.

### Cashflow
- The cashflow chart draws the **accumulated balance** as a line on its own axis: each month's left over added to everything before it (+100 then -50 shows 100, then 50). It is also in the chart's table, and `GET /api/v1/cashflow/months` returns it as `accumulatedCents`. It is the running total of the household's cashflow, not a bank balance.

### Net worth
- The net worth page shows two pie charts of the latest month, assets against credit owed and the share of savings, investments, goals and cash in the assets, instead of a line over time, where a large credit hid the monthly changes. The by-month table stays.

### Insurance
- A new module, `insurance`, keeps the household's insurance policies and the premiums paid on them, in `insurance_policies.csv` and `insurance_payments.csv` (see [Insurance CSV files](docs/modules/insurance/csv.md)). A policy is life, home, car, health or other, and can name the credit that required it in its `credit` column. The policies and their payments can be read through the API, also from a phone. Like every module it runs unless `modules` in `config.yaml` leaves it out; without the two files it is simply empty.
- **Insurance** in the menu lists the policies, active ones first, with what was paid and the credit each one is linked to; each policy has its own page with its payments.
- A credit's page shows its **Linked insurance**: the policies that name it, the insurance paid on them and the credit's real cost (what was paid on the credit plus that insurance). A policy's page links to its credit.
- A phone can record an insurance payment with a movement: a movement in a category with the new `insurance` role can name the policy it paid (`"detail": {"insurance": {"policyId": 3}}`), and its amount becomes a payment on that policy in the movement's month. Home warns when a month's insurance expenses are more than the payments recorded (`unassigned_insurance`). To use it, set `insurance` in the `role` column of your insurance category in `cashflow_categories.csv`.

## [v0.3.0] - 2026-12-03

Goal accounts can have an owner and a phone can deposit into them; the server can also back up its database and create each month's goal allocations by itself. **Update the two goals CSV files before starting** (see Goals).

### Goals
- A goal account can have an owner (`owner` in `goal_accounts.csv`; empty means the household), and a phone can record an expense of a category with the goals role as a deposit into one of the person's own goal accounts or one with no owner. **Update `goal_accounts.csv` and `goal_account_movements.csv` before starting**: the first gets an `owner` column after `name`, the second a `movement` column at the end (both can stay empty). The goal account list also returns the owner.
### Database backups
- Keep a daily copy of the database by setting `backup` (`dir` and `keep`) in `config.yaml`. The copy is made while the server runs, at start-up and once a day, and the oldest ones beyond `keep` are removed. Without `keep` nothing is backed up.

### Background jobs
- A running server now creates the goal allocations of a new month by itself, once a day, so it no longer has to be restarted at the start of each month. It also forgets expired login failures every 15 minutes. Each job has its own schedule (see [Background jobs](docs/architecture/overview.md#background-jobs)).

## [v0.2.0] - 2026-11-26

The server can now run only some of its features, for a household that wants, say, just the cashflow.

### Modules
- The server can run only the features you choose with `modules` in `config.yaml` (cashflow, goals, savings, credits, investments); by default all of them run, and `GET /api/v1/info` lists the ones that do. A feature that is left out has no pages in the web app and its CSV files are not used.
- A phone's movement that says where its money went (a savings deposit, investment contributions or a credit payment) is refused when that feature is not running; movements without such a detail are still saved.
- The Home page and Net worth show only the features that are running: figures, lists, warnings and columns of a feature that is left out are not there.
- Each module can run alone: the demo data is tested with every module on its own and in groups, and the linter rejects a module that imports another. See [docs/modules](docs/modules/README.md).

## [v0.1.0] - 2026-11-24

First public release. The household's data is kept in CSV files that the server imports on start and writes back; the web app and the JSON API read it, and enrolled phones add cashflow movements.

### Cashflow
- A ledger of money in and out, per person and per month: what came in, went out and was left over, where it went by category, and the movements behind each total.
- A monthly budget by group (essential, goals and savings, investments and so on), set from the month's income, with how much of each group was used.
- A phone can send movements, with the savings account, investment accounts or credit payment each one went to; the server saves them and keeps the CSV files in step.

### Goals
- Goal accounts with monthly deposits, goals that are funded by monthly allocations, a balance per goal, a projection of when each will be reached and the money not yet given to any goal.

### Credits
- Credit contracts with every payment split into principal and interest, the outstanding principal and the total cost, and the payments that are due.

### Investments
- Accounts (a person's or the household's) with their instruments, the money put in, what each holding is worth in monthly snapshots and the gain against money in.

### Savings
- Savings accounts with deposits, withdrawals and observed balances, and progress towards an optional target.

### Overview
- A home page with the month at a glance, what needs attention, and a net worth history.

### Web app
- Light and dark themes, a Portuguese version that follows the browser's language, and a Settings page for the theme, language, text size, table rows and accent colour, kept in the browser only.
- Pages say what they are reading and when they were last refreshed.

### Phones
- Phones are enrolled with a one-time code and then read goals, credits, investments, savings and the budget with a device token, and send cashflow movements.
