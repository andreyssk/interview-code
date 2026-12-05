package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/app/interview-prep/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
)

const maxSQLRows = 200

type sqlResult struct {
	Columns   []string    `json:"columns"`
	Rows      [][]*string `json:"rows"`
	Truncated bool        `json:"truncated"`
}

type sqlTable struct {
	Schema  string     `json:"schema"`
	Name    string     `json:"name"`
	Preview *sqlResult `json:"preview"`
}

func (a *API) sqlTables(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), defaultRunSeconds*time.Second)
	defer cancel()
	tables, err := listSQLTables(ctx, a.sqlRunner)
	if err != nil {
		fail(w, err, "list practice database tables")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, tables)
}

func listSQLTables(ctx context.Context, config *pgconn.Config) ([]sqlTable, error) {
	conn, err := pgconn.ConnectConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("connect to SQL practice database: %w", err)
	}
	defer conn.Close(ctx)
	conn.Frontend().SetMaxBodyLen(2 * maxOutput)

	// Temporary tables belong to individual sessions. Inspect the current database
	// without running a task's setup script, which can change its contents.
	rows := conn.ExecParams(ctx, `
		SELECT n.nspname, c.relname
		FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p', 'f') AND c.relpersistence <> 't'
		  AND n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
		ORDER BY n.nspname, c.relname`, nil, nil, nil, nil)
	tables := []sqlTable{}
	for rows.NextRow() {
		values := rows.Values()
		tables = append(tables, sqlTable{Schema: string(values[0]), Name: string(values[1])})
	}
	if _, err := rows.Close(); err != nil {
		return nil, err
	}

	// Keep a locked table from blocking the rest of the previews.
	if err := conn.Exec(ctx, "SET lock_timeout = '250ms'").Close(); err != nil {
		return nil, err
	}
	for i := range tables {
		if conn.IsClosed() || ctx.Err() != nil {
			break
		}
		table := &tables[i]
		name := pgx.Identifier{table.Schema, table.Name}.Sanitize()
		rows := conn.ExecParams(ctx, "SELECT * FROM "+name+" LIMIT $1",
			[][]byte{[]byte(strconv.Itoa(maxSQLRows + 1))}, nil, nil, nil)
		preview, _, err := readSQLResult(rows)
		if err == nil {
			table.Preview = preview
		}
	}
	return tables, nil
}

func (a *API) runSQL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TaskSlug string `json:"taskSlug"`
		Code     string `json:"code"`
		Prepare  bool   `json:"prepare"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.TaskSlug == "" || len(req.TaskSlug) > maxSlug || (!req.Prepare && (strings.TrimSpace(req.Code) == "" || strings.ContainsRune(req.Code, 0))) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a task slug and SQL statement are required"})
		return
	}
	setup, taskLimit, err := a.store.SQLTaskRunInfo(r.Context(), req.TaskSlug)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "SQL task not found"})
		return
	}
	if err != nil {
		fail(w, err, "SQL task run info")
		return
	}
	limitSec := defaultRunSeconds
	if taskLimit != nil {
		limitSec = max(1, min(*taskLimit, maxRunSeconds))
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(limitSec)*time.Second)
	defer cancel()
	key := sqlSessionKey{userID: currentUser(r).ID, taskSlug: req.TaskSlug}
	result, output, err := a.executeSQL(ctx, key, limitSec, req.Prepare, setup, req.Code)
	resp := runResponse{
		OK: err == nil, Stage: "run", Output: output, TimeLimitSec: limitSec, SQL: result,
		DurationMs: time.Since(start).Milliseconds(),
	}
	if err != nil {
		resp.ExitCode = 1
		var pgErr *pgconn.PgError
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || (errors.As(err, &pgErr) && pgErr.Code == "57014") {
			resp.TimedOut = true
		}
		resp.Output = err.Error()
	}
	resp.Status = statusOf(resp)
	writeJSON(w, http.StatusOK, resp)
}

func openSQLConnection(ctx context.Context, config *pgconn.Config) (*pgconn.PgConn, error) {
	conn, err := pgconn.ConnectConfig(ctx, config)
	if err != nil {
		log.Printf("connect to SQL practice database: %v", err)
		return nil, errors.New("Could not connect to the SQL practice database")
	}
	conn.Frontend().SetMaxBodyLen(2 * maxOutput)
	return conn, nil
}

func closeSQLConnection(conn *pgconn.PgConn) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn.Close(ctx)
}

func (a *API) executeSQL(ctx context.Context, key sqlSessionKey, limitSec int, prepare bool, setup, query string) (*sqlResult, string, error) {
	if prepare && strings.TrimSpace(setup) == "" {
		return nil, "", errors.New("This task has no database setup script")
	}
	session, err := a.sqlSessions.acquire(key, prepare)
	if err != nil {
		return nil, "", err
	}
	if session != nil {
		defer a.sqlSessions.release(key, session)
	}

	var conn *pgconn.PgConn
	if !prepare && session != nil {
		conn = session.conn
	}
	if conn == nil {
		conn, err = openSQLConnection(ctx, a.sqlRunner)
		if err != nil {
			return nil, "", err
		}
		defer func() {
			if session == nil || session.conn != conn {
				closeSQLConnection(conn)
			}
		}()
	}

	// The server also enforces a timeout if the client disconnects while a statement is running.
	if _, err := conn.ExecParams(ctx, `SELECT set_config('statement_timeout', $1, false)`,
		[][]byte{[]byte(strconv.Itoa(limitSec * 1000))}, nil, nil, nil).Close(); err != nil {
		return nil, "", err
	}
	if prepare {
		if err := conn.Exec(ctx, setup).Close(); err != nil {
			return nil, "", fmt.Errorf("task setup: %w", err)
		}
		query = `SELECT relname AS "Temporary table"
			FROM pg_catalog.pg_class
			WHERE relnamespace = pg_catalog.pg_my_temp_schema() AND relkind IN ('r', 'p', 'v')
			ORDER BY relname`
	}
	// PostgreSQL commits a successful statement in its own transaction. The result
	// must be consumed even if the display limit is reached before that commit.
	result, tag, err := readSQLResult(conn.ExecParams(ctx, query, nil, nil, nil, nil))
	if !prepare && session != nil && !conn.IsClosed() && conn.TxStatus() != 'I' {
		// Match a standalone run: a transaction left open by the query is rolled back.
		rollbackCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		rollbackErr := conn.Exec(rollbackCtx, "ROLLBACK").Close()
		cancel()
		if rollbackErr != nil {
			closeSQLConnection(conn)
		}
	}
	if err != nil {
		return nil, "", err
	}
	if prepare {
		if session.conn != nil {
			closeSQLConnection(session.conn)
		}
		session.conn = conn
	}
	if len(result.Columns) == 0 && !tag.Select() {
		return nil, tag.String(), nil
	}
	return result, "", nil
}

func readSQLResult(rows *pgconn.ResultReader) (*sqlResult, pgconn.CommandTag, error) {
	result := &sqlResult{Columns: []string{}, Rows: [][]*string{}}
	for _, field := range rows.FieldDescriptions() {
		result.Columns = append(result.Columns, field.Name)
	}
	header, _ := json.Marshal(result.Columns)
	size := len(header)
	for rows.NextRow() {
		if result.Truncated {
			continue
		}
		if len(result.Rows) == maxSQLRows {
			result.Truncated = true
			continue
		}
		row := make([]*string, len(result.Columns))
		for i, raw := range rows.Values() {
			if raw != nil {
				value := string(raw)
				row[i] = &value
			}
		}
		encoded, _ := json.Marshal(row)
		size += len(encoded) + 1
		if size > maxOutput {
			result.Truncated = true
			continue
		}
		result.Rows = append(result.Rows, row)
	}
	tag, err := rows.Close()
	var oversized *pgproto3.ExceededMaxBodyLenErr
	if errors.As(err, &oversized) {
		return nil, tag, errors.New("PostgreSQL returned a row that exceeds the runner's size limit")
	}
	return result, tag, err
}
