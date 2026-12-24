package order

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rabiya-abduljelil/addis-eats-api/internal/user"
)

type Store interface {
	Create(ctx context.Context, o Order) error
	ByID(ctx context.Context, id string) (Order, error)
	ListForRole(ctx context.Context, userID string, role user.Role, page, limit int) ([]Order, int, error)
	TransitionStatus(ctx context.Context, id string, next Status, actorID string, role user.Role) (Order, error)
	CreateComplaint(ctx context.Context, c Complaint) (Complaint, error)
	UpdateComplaintCategory(ctx context.Context, id, category string)
}

type MemoryStore struct {
	mu         sync.RWMutex
	orders     map[string]Order
	complaints map[string]Complaint
	orderSeq   int
	compSeq    int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders:     make(map[string]Order),
		complaints: make(map[string]Complaint),
	}
}

func (s *MemoryStore) NextOrderID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orderSeq++
	return fmt.Sprintf("ord-%04d", s.orderSeq)
}

func (s *MemoryStore) Create(_ context.Context, o Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders[o.ID] = o
	return nil
}

func (s *MemoryStore) ByID(_ context.Context, id string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return o, nil
}

func (s *MemoryStore) ListForRole(_ context.Context, userID string, role user.Role, page, limit int) ([]Order, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []Order
	for _, o := range s.orders {
		switch role {
		case user.RoleCustomer:
			if o.UserID == userID {
				filtered = append(filtered, o)
			}
		case user.RoleRestaurant:
			if o.RestaurantID == userID {
				filtered = append(filtered, o)
			}
		case user.RoleCourier:
			isMine := o.CourierID != nil && *o.CourierID == userID
			isOpen := o.Status == StatusAccepted
			if isMine || isOpen {
				filtered = append(filtered, o)
			}
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].ID > filtered[j].ID
	})

	total := len(filtered)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	start := (page - 1) * limit
	if start >= total {
		return []Order{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

func (s *MemoryStore) TransitionStatus(_ context.Context, id string, next Status, actorID string, role user.Role) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	if err := o.Transition(next, actorID, role); err != nil {
		return Order{}, err
	}
	s.orders[id] = o
	return o, nil
}

func (s *MemoryStore) CreateComplaint(_ context.Context, c Complaint) (Complaint, error) {
	if strings.TrimSpace(c.Text) == "" {
		return Complaint{}, fmt.Errorf("%w: complaint text is required", ErrValidation)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[c.OrderID]; !exists {
		return Complaint{}, ErrNotFound
	}

	s.compSeq++
	c.ID = fmt.Sprintf("cmp-%04d", s.compSeq)
	c.Category = "pending_triage"
	c.CreatedAt = time.Now().UTC()
	s.complaints[c.ID] = c
	return c, nil
}

func (s *MemoryStore) UpdateComplaintCategory(_ context.Context, id, category string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if c, ok := s.complaints[id]; ok {
		c.Category = category
		s.complaints[id] = c
	}
}
