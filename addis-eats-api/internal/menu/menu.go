package menu

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound   = errors.New("dish not found")
	ErrValidation = errors.New("dish validation failed")
)

type Dish struct {
	ID           string    `json:"id"`
	RestaurantID string    `json:"restaurant_id"`
	Name         string    `json:"name"`
	PriceSantim  int64     `json:"price_santim"`
	IsFasting    bool      `json:"is_fasting"`
	IsAvailable  bool      `json:"is_available"`
	ImageKey     string    `json:"image_key,omitempty"`
	ImageType    string    `json:"image_type,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Filter struct {
	Query       string
	FastingOnly bool
}

type Store interface {
	All(ctx context.Context, f Filter) ([]Dish, error)
	ByID(ctx context.Context, id string) (Dish, error)
	Create(ctx context.Context, d Dish) error
	Update(ctx context.Context, d Dish) error
	SetImage(ctx context.Context, id, imageKey, imageType string) error
}
