CREATE TABLE xp_awards (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('task', 'quiz', 'skill')),
    item_key TEXT NOT NULL,
    topic TEXT NOT NULL CHECK (topic IN ('go', 'sql', 'java', 'other')),
    xp NUMERIC(4, 1) NOT NULL CHECK (xp <> 0),
    correct BOOLEAN GENERATED ALWAYS AS (xp > 0) STORED,
    earned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, kind, item_key, correct)
);
