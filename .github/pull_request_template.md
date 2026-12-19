## What and why

## Documentation checklist

Tick or write "not needed" ([details](https://github.com/tiagorocha94/household-webapp/blob/main/docs/development/workflow.md#documentation-checklist)):

- [ ] `CHANGELOG.md` `[Unreleased]`, if a user can see the difference
- [ ] `openapi.yaml` and `make web-types`, if a route or an answer changed
- [ ] `docs/modules/<module>/`, `database.md` and `frontend.md`, if tables, CSV files or screens changed
- [ ] Module lists (`AGENTS.md`, `README.md`, `docs/README.md`) and the phone's side, if a module or the contract changed
- [ ] `backlog.md`: remove what this finished

## Checks

- [ ] `make check` and `make lint` (`make web-check` for the web)
