-- Tags on cashflow movements (ADR 025): up to three short labels a phone puts on
-- a movement, so the web interface can later group spending across categories.
-- A tag is stored in lower case, so "Holiday" and "holiday" are one tag; the
-- Go code (cashflow.NormalizeTags) trims, lowercases and limits the count, and
-- this table checks what the database can: the length and the two characters
-- the movements CSV file uses to separate tags. Removing a movement removes its
-- tags.
CREATE TABLE IF NOT EXISTS cashflow_movement_tags (
    movement_id INTEGER NOT NULL,
    tag TEXT NOT NULL CHECK (LENGTH(tag) BETWEEN 1 AND 24 AND tag NOT GLOB '*[|,]*'),
    PRIMARY KEY (movement_id, tag),
    FOREIGN KEY (movement_id) REFERENCES cashflow_movements(id) ON DELETE CASCADE
) WITHOUT ROWID;

-- Grouping and suggestions look a tag up across movements.
CREATE INDEX IF NOT EXISTS idx_cashflow_movement_tags_tag
ON cashflow_movement_tags (tag);
