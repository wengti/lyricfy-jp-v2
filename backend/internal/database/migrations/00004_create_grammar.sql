-- +goose Up

-- The grammar collection: topics (such as "Past tense"), each holding an ordered list of
-- entries, each a question and its answer ("るverb (ichidan)" -> "た"). Unlike the dictionary it
-- records no quiz results: revision hides and reveals answers on the page and stores nothing.
CREATE TABLE grammar_topics (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE,
    -- Set by the application, as in dictionary_entries
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE grammar_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Deleting a topic deletes its entries
    topic_id uuid NOT NULL REFERENCES grammar_topics (id) ON DELETE CASCADE,
    -- The entry's place in its topic, counting from 1. Reordering renumbers the topic's entries
    -- in one transaction; the constraint is deferred so that rows can swap places mid-way.
    position integer NOT NULL CHECK (position > 0),
    question text NOT NULL,
    answer text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    -- Also the index that lists a topic's entries in order
    CONSTRAINT grammar_entries_position_key UNIQUE (topic_id, position) DEFERRABLE INITIALLY DEFERRED
);

-- +goose Down

DROP TABLE grammar_entries;
DROP TABLE grammar_topics;
