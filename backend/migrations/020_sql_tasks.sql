ALTER TABLE tasks ADD COLUMN sql_setup TEXT;

ALTER TABLE attempts DROP CONSTRAINT attempts_language_check;
ALTER TABLE attempts ADD CONSTRAINT attempts_language_check CHECK (language IN ('go', 'java', 'sql'));
