package domain

import (
	"fmt"
	"strings"
	"time"
)

func NewSale(
	id string,
	cashierID string,
	customerID *string,
	method PaymentMethod,
	discountSantim int64,
	items []SaleItem,
	now time.Time,
) (Sale, error) {
	if len(items) == 0 {
		return Sale{}, fmt.Errorf("%w: sale must have at least one item", ErrValidation)
	}
	if discountSantim < 0 {
		return Sale{}, fmt.Errorf("%w: discount cannot be negative", ErrValidation)
	}

	switch method {
	case PaymentCash, PaymentMobileMoney, PaymentCredit:
	default:
		return Sale{}, fmt.Errorf("%w: invalid payment method", ErrValidation)
	}

	if method == PaymentCredit && (customerID == nil || strings.TrimSpace(*customerID) == "") {
		return Sale{}, fmt.Errorf("%w: customer_id is required for credit sales", ErrValidation)
	}

	var subtotal int64
	copiedItems := make([]SaleItem, len(items))
	for i, item := range items {
		if item.Quantity <= 0 {
			return Sale{}, fmt.Errorf("%w: item quantity must be positive", ErrValidation)
		}
		if item.UnitSantim < 0 {
			return Sale{}, fmt.Errorf("%w: unit price cannot be negative", ErrValidation)
		}
		item.SaleID = id
		copiedItems[i] = item
		subtotal += int64(item.Quantity) * item.UnitSantim
	}

	if discountSantim > subtotal {
		return Sale{}, fmt.Errorf("%w: discount cannot exceed subtotal", ErrValidation)
	}

	taxable := subtotal - discountSantim
	vat := (taxable*15 + 50) / 100
	total := taxable + vat

	return Sale{
		ID:             id,
		CashierID:      cashierID,
		CustomerID:     customerID,
		Status:         SaleCompleted,
		PaymentMethod:  method,
		SubtotalSantim: subtotal,
		DiscountSantim: discountSantim,
		VatSantim:      vat,
		TotalSantim:    total,
		Items:          copiedItems,
		CreatedAt:      now.UTC(),
	}, nil
}

func (s *Sale) Void(actorID, reason string, now time.Time) error {
	if s.Status == SaleVoided {
		return fmt.Errorf("%w: sale is already voided", ErrInvalidTransition)
	}
	if s.Status != SaleCompleted {
		return fmt.Errorf("%w: cannot void sale from status %s", ErrInvalidTransition, s.Status)
	}

	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return fmt.Errorf("%w: void reason is required", ErrValidation)
	}

	voidTime := now.UTC()
	s.Status = SaleVoided
	s.VoidReason = &trimmed
	s.VoidedBy = &actorID
	s.VoidedAt = &voidTime
	return nil
}
