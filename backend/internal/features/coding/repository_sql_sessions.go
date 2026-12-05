package coding

import (
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	sqlSessionIdleTimeout = 30 * time.Minute
	maxSQLSessions        = 32
)

type sqlSessionKey struct {
	userID   int64
	taskSlug string
}

type sqlSession struct {
	conn *pgconn.PgConn
	// A nil timer means a request has exclusive use of the session.
	idleTimer *time.Timer
}

type sqlSessions struct {
	mu       sync.Mutex
	sessions map[sqlSessionKey]*sqlSession
}

func (s *sqlSessions) acquire(key sqlSessionKey, prepare bool) (*sqlSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session := s.sessions[key]; session != nil {
		if session.idleTimer == nil {
			return nil, errors.New("A SQL run for this problem is already in progress")
		}
		session.idleTimer.Stop()
		session.idleTimer = nil
		return session, nil
	}
	if !prepare {
		return nil, nil
	}
	if len(s.sessions) >= maxSQLSessions {
		return nil, errors.New("The SQL practice database has reached its setup session limit")
	}
	if s.sessions == nil {
		s.sessions = make(map[sqlSessionKey]*sqlSession)
	}
	session := &sqlSession{}
	s.sessions[key] = session
	return session, nil
}

func (s *sqlSessions) release(key sqlSessionKey, session *sqlSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session.conn == nil || session.conn.IsClosed() {
		delete(s.sessions, key)
		return
	}
	// A stopped timer may already be waiting for the lock. Only the current timer can expire the session.
	var timer *time.Timer
	timer = time.AfterFunc(sqlSessionIdleTimeout, func() {
		s.mu.Lock()
		if session.idleTimer != timer {
			s.mu.Unlock()
			return
		}
		delete(s.sessions, key)
		s.mu.Unlock()
		closeSQLConnection(session.conn)
	})
	session.idleTimer = timer
}
