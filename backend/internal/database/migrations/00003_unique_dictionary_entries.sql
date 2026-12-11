-- +goose Up

-- A word is identified by its spelling and reading together: the same kanji with another
-- reading (上手: じょうず, うわて) is another word. Fails if the table already holds duplicates.
CREATE UNIQUE INDEX dictionary_entries_word_idx ON dictionary_entries (japanese_text, hiragana);

-- +goose Down

DROP INDEX dictionary_entries_word_idx;
