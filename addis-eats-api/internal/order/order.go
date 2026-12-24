package order

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rabiya-abduljelil/addis-eats-api/internal/delivery"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/user"
)

var (
	ErrNotFound          = errors.New("order not found")
	ErrEmptyOrder        = errors.New("order has no items")
	ErrValidation        = errors.New("order validation failed")
	ErrInvalidTransition = errors.New("invalid order state transition")
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusAccepted  Status = "accepted"
	StatusPreparing Status = "preparing"
	StatusOnTheWay  Status = "on_the_way"
	StatusDelivered Status = "delivered"
	StatusCancelled Status = "cancelled"
)

type OrderItem struct {
	OrderID    string `json:"order_id"`
	DishID     string `json:"dish_id"`
	Quantity   int    `json:"quantity"`
	UnitSantim int64  `json:"unit_santim"`
}

type Order struct {
	ID             string      `json:"id"`
	UserID         string      `json:"user_id"`
	CourierID      *string     `json:"courier_id,omitempty"`
	RestaurantID   string      `json:"restaurant_id"`
	Area           string      `json:"area"`
	Status         Status      `json:"status"`
	SubtotalSantim int64       `json:"subtotal_santim"`
	DeliverySantim int64       `json:"delivery_santim"`
	ServiceSantim  int64       `json:"service_santim"`
	TotalSantim    int64       `json:"total_santim"`
	Items          []OrderItem `json:"items"`
	CreatedAt      time.Time   `json:"created_at"`
}

type Complaint struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	UserID    string    `json:"user_id"`
	Text      string    `json:"text"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
}

var validAreas = map[string]bool{
	"Bole":      true,
	"Kazanchis": true,
	"Piassa":    true,
	"Megenagna": true,
	"Yeka":      true,
	"CMC":       true,
}

func NewOrder(
	id string,
	userID string,
	restaurantID string,
	area string,
	items []OrderItem,
	now time.Time,
) (Order, error) {
	if len(items) == 0 {
		return Order{}, fmt.Errorf("%w: %v", ErrValidation, ErrEmptyOrder)
	}
	trimmedArea := strings.TrimSpace(area)
	if !validAreas[trimmedArea] {
		return Order{}, fmt.Errorf("%w: unsupported delivery area %q", ErrValidation, area)
	}

	var subtotal int64
	copiedItems := make([]OrderItem, len(items))
	for i, it := range items {
		if it.Quantity <= 0 || it.Quantity > 20 {
			return Order{}, fmt.Errorf("%w: quantity must be between 1 and 20", ErrValidation)
		}
		if it.UnitSantim < 0 {
			return Order{}, fmt.Errorf("%w: unit price cannot be negative", ErrValidation)
		}
		it.OrderID = id
		copiedItems[i] = it
		subtotal += int64(it.Quantity) * it.UnitSantim
	}

	deliveryFee := int64(delivery.FeeForArea(trimmedArea, int(subtotal)))
	serviceFee := (subtotal*5 + 50) / 100 // 5% platform service fee rounded to nearest santim
	total := subtotal + deliveryFee + serviceFee

	return Order{
		ID:             id,
		UserID:         userID,
		RestaurantID:   restaurantID,
		Area:           trimmedArea,
		Status:         StatusPending,
		SubtotalSantim: subtotal,
		DeliverySantim: deliveryFee,
		ServiceSantim:  serviceFee,
		TotalSantim:    total,
		Items:          copiedItems,
		CreatedAt:      now.UTC(),
	}, nil
}

// Transition enforces the Day 71 Slide 9 six-state transition table across all three roles.
func (o *Order) Transition(next Status, actorID string, role user.Role) error {
	switch o.Status {
	case StatusPending:
		if role == user.RoleCustomer && next == StatusCancelled {
			o.Status = next
			return nil
		}
		if role == user.RoleRestaurant && (next == StatusAccepted || next == StatusCancelled) {
			o.Status = next
			return nil
		}

	case StatusAccepted:
		if role == user.RoleCourier && next == StatusPreparing {
			o.CourierID = &actorID
			o.Status = next
			return nil
		}

	case StatusPreparing:
		if role == user.RoleCourier && next == StatusOnTheWay {
			if o.CourierID == nil {
				o.CourierID = &actorID
			}
			o.Status = next
			return nil
		}

	case StatusOnTheWay:
		if role == user.RoleCourier && next == StatusDelivered {
			if o.CourierID == nil {
				o.CourierID = &actorID
			}
			o.Status = next
			return nil
		}

	case StatusDelivered, StatusCancelled:
		return fmt.Errorf("%w: order in terminal state %q cannot move to %q", ErrInvalidTransition, o.Status, next)
	}

	return fmt.Errorf("%w: role %q cannot move order from %q to %q", ErrInvalidTransition, role, o.Status, next)
}
