CREATE TABLE question_encounters (
    question_id  BIGINT NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    position     INTEGER NOT NULL,
    source       TEXT NOT NULL,
    company_slug TEXT REFERENCES companies (slug) ON UPDATE CASCADE ON DELETE RESTRICT,
    PRIMARY KEY (question_id, position)
);
CREATE INDEX idx_question_encounters_company ON question_encounters (company_slug, question_id);

-- The old tags have no source-to-company association. Keep each as a separate encounter.
WITH legacy AS (
    SELECT question_id, source_slug AS source, NULL::text AS company_slug FROM question_sources
    UNION ALL
    SELECT question_id, '' AS source, company_slug FROM question_companies
)
INSERT INTO question_encounters (question_id, position, source, company_slug)
SELECT q.id, row_number() OVER (PARTITION BY q.id ORDER BY l.source, l.company_slug),
       COALESCE(l.source, ''), l.company_slug
FROM questions q
LEFT JOIN legacy l ON l.question_id = q.id;

DROP TABLE question_sources;
DROP TABLE question_companies;
