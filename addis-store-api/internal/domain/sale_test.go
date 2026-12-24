package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewSale_Computes15PercentVAT(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	items := []SaleItem{
		{ProductID: "COS-002", Quantity: 2, UnitSantim: 38000},
		{ProductID: "SAL-015", Quantity: 1, UnitSantim: 840000},
	}

	sale, err := NewSale("S-001067", "u-dawit", nil, PaymentMobileMoney, 12000, items, now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if sale.SubtotalSantim != 916000 {
		t.Errorf("expected subtotal 916000, got %d", sale.SubtotalSantim)
	}
	if sale.VatSantim != 135600 {
		t.Errorf("expected vat 135600, got %d", sale.VatSantim)
	}
	if sale.TotalSantim != 1039600 {
		t.Errorf("expected total 1039600, got %d", sale.TotalSantim)
	}
	if sale.Status != SaleCompleted {
		t.Errorf("expected status completed, got %s", sale.Status)
	}
}

func TestSaleVoid_EnforcesStateMachine(t *testing.T) {
	now := time.Now().UTC()
	items := []SaleItem{{ProductID: "COS-018", Quantity: 1, UnitSantim: 32000}}

	sale, err := NewSale("S-001068", "u-dawit", nil, PaymentCash, 0, items, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := sale.Void("u-dawit", "customer changed mind", now); err != nil {
		t.Fatalf("expected void to succeed, got %v", err)
	}
	if sale.Status != SaleVoided {
		t.Errorf("expected status voided, got %s", sale.Status)
	}

	err = sale.Void("u-owner", "duplicate void", now)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}
