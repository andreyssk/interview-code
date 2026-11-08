CREATE TABLE refine_skills (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(btrim(name)) > 0)
);

CREATE UNIQUE INDEX refine_skills_name ON refine_skills (lower(name));

CREATE TABLE refine_questions (
    id BIGSERIAL PRIMARY KEY,
    skill_id BIGINT NOT NULL REFERENCES refine_skills (id) ON DELETE CASCADE,
    prompt TEXT NOT NULL CHECK (length(btrim(prompt)) > 0),
    language TEXT NOT NULL CHECK (language IN ('go', 'java', 'sql')),
    answer TEXT NOT NULL CHECK (length(btrim(answer)) > 0)
);

CREATE INDEX refine_questions_skill ON refine_questions (skill_id, id);
