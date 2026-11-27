GRANT CONNECT, CREATE, TEMPORARY ON DATABASE sql_practice TO sql_runner;
GRANT USAGE, CREATE ON SCHEMA public TO sql_runner;
ALTER ROLE sql_runner IN DATABASE sql_practice SET search_path = public;
