package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo  *repository
	limit *limiter
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{repo: &repository{pool: pool}, limit: newLimiter()}
}

const (
	sessionTTL     = 30 * 24 * time.Hour
	minPassword    = 8
	maxPasswordLen = 72 // bcrypt ignores everything after 72 bytes
	settingSignup  = "signup_enabled"
	maxFailures    = 5
	lockFor        = 15 * time.Minute
)

var (
	usernameRe        = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)
	errLoginLocked    = errors.New("too many failed attempts, try again later")
	errBadCredentials = errors.New("wrong username or password")
	errWrongPassword  = errors.New("current password is wrong")
)

func (s *Service) SignupEnabled(ctx context.Context) bool {
	value, err := s.repo.setting(ctx, settingSignup, "false")
	return err == nil && value == "true"
}

func (s *Service) setSignupEnabled(ctx context.Context, enabled bool) error {
	return s.repo.setSetting(ctx, settingSignup, strconv.FormatBool(enabled))
}

func (s *Service) signup(ctx context.Context, username, password string) (domain.User, error) {
	username = strings.TrimSpace(username)
	if !usernameRe.MatchString(username) {
		return domain.User{}, domain.ValidationError("username: 3-32 characters, letters, digits, _ . -")
	}
	if msg := checkPassword(password); msg != "" {
		return domain.User{}, domain.ValidationError(msg)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	return s.repo.CreateUser(ctx, username, hash, "user", false)
}

func (s *Service) login(ctx context.Context, username, password, ip string) (domain.User, error) {
	username = strings.TrimSpace(username)
	key := strings.ToLower(username) + "|" + ip
	if s.limit.locked(key) {
		return domain.User{}, errLoginLocked
	}
	user, hash, err := s.repo.UserByUsername(ctx, username)
	if errors.Is(err, domain.ErrNotFound) {
		hash = dummyHash
	} else if err != nil {
		return domain.User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || err != nil {
		s.limit.fail(key)
		return domain.User{}, errBadCredentials
	}
	s.limit.reset(key)
	return user, nil
}

func (s *Service) startSession(ctx context.Context, userID int64) (string, time.Time, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	expires := time.Now().Add(sessionTTL)
	return token, expires, s.repo.CreateSession(ctx, hashToken(token), userID, expires)
}

func (s *Service) SessionUser(ctx context.Context, token string) (domain.User, error) {
	return s.repo.SessionUser(ctx, hashToken(token))
}

func (s *Service) logout(ctx context.Context, token string) {
	_ = s.repo.DeleteSession(ctx, hashToken(token))
}

func (s *Service) changePassword(ctx context.Context, userID int64, current, next string, sessionToken *string) error {
	hash, err := s.repo.PasswordHash(ctx, userID)
	if err != nil {
		return fmt.Errorf("password hash: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(current)) != nil {
		return errWrongPassword
	}
	if msg := checkPassword(next); msg != "" {
		return domain.ValidationError(msg)
	}
	if next == current {
		return domain.ValidationError("choose a different password")
	}
	newHash, err := hashPassword(next)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if err := s.repo.SetPassword(ctx, userID, newHash, false); err != nil {
		return fmt.Errorf("set password: %w", err)
	}
	if sessionToken != nil {
		_ = s.repo.DeleteUserSessions(ctx, userID, hashToken(*sessionToken))
	}
	return nil
}

func (s *Service) listUsers(ctx context.Context) ([]domain.User, error) {
	return s.repo.ListUsers(ctx)
}

func (s *Service) resetPassword(ctx context.Context, userID int64) (string, error) {
	password, err := tempPassword()
	if err != nil {
		return "", fmt.Errorf("temp password: %w", err)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	if err := s.repo.SetPassword(ctx, userID, hash, true); err != nil {
		return "", err
	}
	_ = s.repo.DeleteUserSessions(ctx, userID, "")
	return password, nil
}

// Bootstrap creates the first admin from the environment (once) and gives pre-account data to them.
func (s *Service) Bootstrap(ctx context.Context, username, password string) error {
	_ = s.repo.PurgeSessions(ctx)
	if username == "" || password == "" {
		log.Printf("ADMIN_USERNAME/ADMIN_PASSWORD not set: no admin account is created")
		return nil
	}
	u, _, err := s.repo.UserByUsername(ctx, username)
	if errors.Is(err, domain.ErrNotFound) {
		hash, herr := hashPassword(password)
		if herr != nil {
			return herr
		}
		if u, err = s.repo.CreateUser(ctx, username, hash, "admin", false); err != nil {
			return err
		}
		log.Printf("created admin %q", username)
	} else if err != nil {
		return err
	} else if u.Role != "admin" {
		if err := s.repo.SetRole(ctx, u.ID, "admin"); err != nil {
			return err
		}
	}
	if password == "admin" {
		log.Printf("WARNING: the admin password is the default; change it before exposing the app")
	}
	return s.repo.ClaimOrphans(ctx, u.ID)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func hashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// dummyHash makes a login for an unknown user cost the same as a real one.
var dummyHash, _ = hashPassword("not-a-real-password")

// limiter locks a username+IP pair after repeated failed logins.
type limiter struct {
	mu sync.Mutex
	m  map[string]*failure
}

type failure struct {
	count int
	until time.Time
	last  time.Time
}

func newLimiter() *limiter { return &limiter{m: map[string]*failure{}} }

func (l *limiter) locked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.m[key]
	return f != nil && time.Now().Before(f.until)
}

func (l *limiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	for k, f := range l.m { // forget old entries
		if now.Sub(f.last) > lockFor && now.After(f.until) {
			delete(l.m, k)
		}
	}
	f := l.m[key]
	if f == nil {
		f = &failure{}
		l.m[key] = f
	}
	f.count++
	f.last = now
	if f.count >= maxFailures {
		f.until = now.Add(lockFor)
		f.count = 0
	}
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}

func checkPassword(pw string) string {
	switch {
	case len(pw) < minPassword:
		return "password: at least 8 characters"
	case len(pw) > maxPasswordLen:
		return "password: at most 72 bytes"
	}
	return ""
}

const tempAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func tempPassword() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = tempAlphabet[int(b)%len(tempAlphabet)]
	}
	return string(buf), nil
}
