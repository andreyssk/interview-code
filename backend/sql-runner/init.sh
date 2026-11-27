#!/bin/sh
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
  -v runner_password="$SQL_RUNNER_PASSWORD" <<'SQL'
CREATE ROLE sql_runner LOGIN PASSWORD :'runner_password' CONNECTION LIMIT 8;
REVOKE ALL ON DATABASE sql_practice FROM PUBLIC;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
ALTER ROLE sql_runner SET statement_timeout = '30s';
ALTER ROLE sql_runner SET idle_in_transaction_session_timeout = '30s';
SQL
