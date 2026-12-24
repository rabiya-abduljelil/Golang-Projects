package menu

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type MemoryStore struct {
	mu     sync.RWMutex
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	now := time.Now().UTC()
	return &MemoryStore{
		dishes: []Dish{
			{ID: "d1", RestaurantID: "u-kategna", Name: "Doro Wat", PriceSantim: 18500, IsFasting: false, IsAvailable: true, CreatedAt: now},
			{ID: "d2", RestaurantID: "u-kategna", Name: "Shiro", PriceSantim: 12000, IsFasting: true, IsAvailable: true, CreatedAt: now},
			{ID: "d3", RestaurantID: "u-kategna", Name: "Tibs", PriceSantim: 24000, IsFasting: false, IsAvailable: true, CreatedAt: now},
			{ID: "d4", RestaurantID: "u-kategna", Name: "Injera Basket", PriceSantim: 4500, IsFasting: true, IsAvailable: true, CreatedAt: now},
			{ID: "d5", RestaurantID: "u-kategna", Name: "Misir Wat", PriceSantim: 11000, IsFasting: true, IsAvailable: true, CreatedAt: now},
			{ID: "d6", RestaurantID: "u-kategna", Name: "Kitfo", PriceSantim: 28000, IsFasting: false, IsAvailable: true, CreatedAt: now},
			{ID: "d7", RestaurantID: "u-kategna", Name: "Gomen", PriceSantim: 9000, IsFasting: true, IsAvailable: true, CreatedAt: now},
			{ID: "d8", RestaurantID: "u-kategna", Name: "Firfir", PriceSantim: 14000, IsFasting: false, IsAvailable: true, CreatedAt: now},
		},
	}
}

func (s *MemoryStore) All(_ context.Context, f Filter) ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(f.Query))
	var out []Dish
	for _, d := range s.dishes {
		if !d.IsAvailable {
			continue
		}
		if f.FastingOnly && !d.IsFasting {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(d.Name), q) {
			continue
		}
		out = append(out, d)
	}
	if out == nil {
		out = []Dish{}
	}
	return out, nil
}

func (s *MemoryStore) ByID(_ context.Context, id string) (Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, dish := range s.dishes {
		if dish.ID == id && dish.IsAvailable {
			return dish, nil
		}
	}
	return Dish{}, ErrNotFound
}

func (s *MemoryStore) Create(_ context.Context, d Dish) error {
	if strings.TrimSpace(d.ID) == "" || strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("%w: id and name are required", ErrValidation)
	}
	if d.PriceSantim <= 0 {
		return fmt.Errorf("%w: price_santim must be positive", ErrValidation)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.dishes {
		if existing.ID == d.ID {
			return fmt.Errorf("%w: duplicate dish id", ErrValidation)
		}
	}
	d.IsAvailable = true
	d.CreatedAt = time.Now().UTC()
	s.dishes = append(s.dishes, d)
	return nil
}

func (s *MemoryStore) Update(_ context.Context, d Dish) error {
	if strings.TrimSpace(d.Name) == "" || d.PriceSantim <= 0 {
		return fmt.Errorf("%w: valid name and positive price_santim are required", ErrValidation)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.dishes {
		if existing.ID == d.ID && existing.IsAvailable {
			d.RestaurantID = existing.RestaurantID
			d.ImageKey = existing.ImageKey
			d.ImageType = existing.ImageType
			d.CreatedAt = existing.CreatedAt
			s.dishes[i] = d
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) SetImage(_ context.Context, id, imageKey, imageType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.dishes {
		if existing.ID == id && existing.IsAvailable {
			s.dishes[i].ImageKey = imageKey
			s.dishes[i].ImageType = imageType
			return nil
		}
	}
	return ErrNotFound
}
