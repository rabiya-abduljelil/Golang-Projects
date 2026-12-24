package user

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type RefreshRecord struct {
	TokenHash string
	UserID    string
	ExpiresAt time.Time
	Revoked   bool
}

type MemoryStore struct {
	mu      sync.RWMutex
	users   map[string]User
	refresh map[string]RefreshRecord
}

func hashPass(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizePhone(raw string) string {
	p := strings.ReplaceAll(strings.TrimSpace(raw), " ", "")
	if strings.HasPrefix(p, "09") && len(p) == 10 {
		return "+251" + p[1:]
	}
	return p
}

func NewMemoryStore() *MemoryStore {
	now := time.Now().UTC()
	return &MemoryStore{
		refresh: make(map[string]RefreshRecord),
		users: map[string]User{
			"u-almaz": {
				ID: "u-almaz", Name: "Almaz", Phone: "+251911000001",
				Role: RoleCustomer, PasswordHash: hashPass("customer123"), CreatedAt: now,
			},
			"u-dawit": {
				ID: "u-dawit", Name: "Dawit", Phone: "+251911000002",
				Role: RoleCourier, PasswordHash: hashPass("courier123"), CreatedAt: now,
			},
			"u-kategna": {
				ID: "u-kategna", Name: "Kategna Restaurant", Phone: "+251911000003",
				Role: RoleRestaurant, PasswordHash: hashPass("restaurant123"), CreatedAt: now,
			},
			"u-bereket": {
				ID: "u-bereket", Name: "Bereket", Phone: "+251911000004",
				Role: RoleCustomer, PasswordHash: hashPass("customer123"), CreatedAt: now,
			},
		},
	}
}

func (s *MemoryStore) Authenticate(phone, password string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	norm := normalizePhone(phone)
	hashed := hashPass(password)
	for _, u := range s.users {
		if u.Phone == norm && u.PasswordHash == hashed {
			return u, nil
		}
	}
	return User{}, ErrInvalidCredentials
}

func (s *MemoryStore) SaveRefresh(rec RefreshRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh[rec.TokenHash] = rec
}

func (s *MemoryStore) RotateRefresh(oldHash string, newRec RefreshRecord) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.refresh[oldHash]
	if !ok || rec.Revoked || !rec.ExpiresAt.After(time.Now().UTC()) {
		return User{}, ErrInvalidCredentials
	}
	u, exists := s.users[rec.UserID]
	if !exists {
		return User{}, ErrInvalidCredentials
	}

	rec.Revoked = true
	s.refresh[oldHash] = rec
	newRec.UserID = u.ID
	s.refresh[newRec.TokenHash] = newRec
	return u, nil
}
