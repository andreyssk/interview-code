ALTER TABLE attempts DROP CONSTRAINT attempts_status_check;
ALTER TABLE attempts ADD CONSTRAINT attempts_status_check
    CHECK (status IN ('passed', 'failed', 'compile', 'timeout', 'saved', 'manual'));
