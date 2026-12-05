package coding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
)

const maxSQLRows = 200

type sqlRepository struct {
	config   *pgconn.Config
	sessions sqlSessions
}

func (s *sqlRepository) listTables(ctx context.Context) ([]domain.SQLTable, error) {
	conn, err := pgconn.ConnectConfig(ctx, s.config)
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
	tables := []domain.SQLTable{}
	for rows.NextRow() {
		values := rows.Values()
		tables = append(tables, domain.SQLTable{Schema: string(values[0]), Name: string(values[1])})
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

func (s *sqlRepository) executeSQL(ctx context.Context, key sqlSessionKey, limitSec int, prepare bool, setup, query string) (*domain.SQLResult, string, error) {
	if prepare && strings.TrimSpace(setup) == "" {
		return nil, "", errors.New("This task has no database setup script")
	}
	session, err := s.sessions.acquire(key, prepare)
	if err != nil {
		return nil, "", err
	}
	if session != nil {
		defer s.sessions.release(key, session)
	}

	var conn *pgconn.PgConn
	if !prepare && session != nil {
		conn = session.conn
	}
	if conn == nil {
		conn, err = openSQLConnection(ctx, s.config)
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

func readSQLResult(rows *pgconn.ResultReader) (*domain.SQLResult, pgconn.CommandTag, error) {
	result := &domain.SQLResult{Columns: []string{}, Rows: [][]*string{}}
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
