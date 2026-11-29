ALTER TABLE questions ADD COLUMN follow_ups TEXT[] NOT NULL DEFAULT '{}';
