CREATE TABLE task_sections (
    task_id BIGINT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    section_slug TEXT NOT NULL REFERENCES sections (slug) ON UPDATE CASCADE ON DELETE RESTRICT,
    PRIMARY KEY (task_id, section_slug)
);
