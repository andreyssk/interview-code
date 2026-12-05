package coding

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSQLSetupRunsOnlyOnPrepare(t *testing.T) {
	dsn := os.Getenv("TEST_SQL_RUNNER_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_SQL_RUNNER_DATABASE_URL to test against PostgreSQL")
	}
	config, err := pgconn.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	repo := &sqlRepository{config: config}
	key := sqlSessionKey{userID: 1, taskSlug: "sql-test"}
	t.Cleanup(func() {
		session, err := repo.sessions.acquire(key, false)
		if err != nil {
			t.Error(err)
		} else if session != nil {
			closeSQLConnection(session.conn)
			repo.sessions.release(key, session)
		}
	})

	const setup = "CREATE TEMP TABLE sql_setup_test (value int); INSERT INTO sql_setup_test VALUES (1)"
	const tableExists = "SELECT (to_regclass('pg_temp.sql_setup_test') IS NOT NULL)::text"
	check := func(key sqlSessionKey, prepare bool, code, want string) {
		t.Helper()
		result, _, err := repo.executeSQL(context.Background(), key, 5, prepare, setup, code)
		if err != nil {
			t.Fatal(err)
		}
		if result == nil || len(result.Rows) != 1 || len(result.Rows[0]) != 1 ||
			result.Rows[0][0] == nil || *result.Rows[0][0] != want {
			t.Fatalf("expected a single result cell containing %q, got %+v", want, result)
		}
	}

	check(key, false, tableExists, "false")
	check(key, true, "", "sql_setup_test")
	check(key, false, "UPDATE sql_setup_test SET value = value + 1 RETURNING value", "2")
	check(key, false, "SELECT value FROM sql_setup_test", "2")
	check(sqlSessionKey{userID: 2, taskSlug: key.taskSlug}, false, tableExists, "false")
	check(sqlSessionKey{userID: key.userID, taskSlug: "other-task"}, false, tableExists, "false")
	check(key, true, "", "sql_setup_test")
	check(key, false, "SELECT value FROM sql_setup_test", "1")
}
