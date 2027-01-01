# 025 Movements carry up to three tags, set from the phone

Status: accepted

Context: categories say what money was spent on, but not why or for whom: a
holiday, a child, a renovation. The household wants to see how much a grouping
cost across categories. This is a niche question and not a month-total check,
so a movement that counts in two groups is fine.

Decision:
- **A movement has up to 3 tags.** A tag is trimmed, lowercased, has inner
  spaces collapsed, is at most 24 characters and holds no comma, `|` or control
  character. Duplicates are dropped and the tags are kept in alphabetical order,
  so the same set is always stored and exported the same way.
- **Tags are assigned only from the phone**, through the sync `tags` field, like
  `detail` ([ADR 021](021-details-of-money-moved.md)). Leaving `tags` out keeps
  the movement's tags; `"tags": []` clears them. The web app shows them and
  reports by them: `GET /cashflow/tags` and the **By tag** page give each tag's
  expenses, split by category, for all time or one year. Only expenses count.
- **Storage**: a table `cashflow_movement_tags(movement_id, tag)`, removed with
  its movement. In `cashflow_movements.csv` an optional seventh column `tags`
  holds them joined by `|`.
- **The column is optional.** A six-column file still imports and means no tags;
  the server writes the seventh column when it exports, which happens on every
  start, so nobody edits the file by hand. The import treats the file as
  authoritative, as for every other column.
- **`GET /info` reports `features`** (now `["tags"]`). An old server ignores an
  unknown JSON field and still answers ok, so a phone sends `tags` only when the
  server lists the feature, and re-queues its tagged movements when it first
  does. `syncApi` stays 1: nothing breaks for an old app.

Consequences:
- Update the server first, then the phones.
- A movement with two tags appears in both groups of a report by tag.
- Renaming a tag is not supported; it is a plain value on each movement.
