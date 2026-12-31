-- +goose Up

-- Topic names are unique ignoring case: "past tense" is the same topic as "Past tense". Fails if
-- the table already holds two names that differ only in case.
ALTER TABLE grammar_topics DROP CONSTRAINT grammar_topics_name_key;
CREATE UNIQUE INDEX grammar_topics_name_idx ON grammar_topics (lower(name));

-- +goose Down

DROP INDEX grammar_topics_name_idx;
ALTER TABLE grammar_topics ADD CONSTRAINT grammar_topics_name_key UNIQUE (name);
