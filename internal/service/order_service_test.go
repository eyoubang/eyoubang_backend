package service

import (
	"errands-backend/internal/model"
	"testing"
)

func TestCanTransitOrder(t *testing.T) {
	if !CanTransitOrder(model.OrderStatusPending, model.OrderStatusAssigned) {
		t.Fatal("expected pending -> assigned to be allowed")
	}
	if CanTransitOrder(model.OrderStatusFinished, model.OrderStatusAssigned) {
		t.Fatal("expected finished -> assigned to be rejected")
	}
}

func TestCalcOrderPriceHasMinimum(t *testing.T) {
	price := CalcOrderPrice(0, 0, false)
	if price != 800 {
		t.Fatalf("expected minimum price 800, got %d", price)
	}
}

func TestEnsureOrderAccess(t *testing.T) {
	order := &model.Order{
		UserID:        1,
		CourierUserID: 2,
	}

	if err := ensureOrderAccess(order, 1, model.RoleUser); err != nil {
		t.Fatalf("expected owner access, got %v", err)
	}
	if err := ensureOrderAccess(order, 3, model.RoleUser); err == nil {
		t.Fatal("expected non-owner user to be rejected")
	}
	if err := ensureOrderAccess(order, 2, model.RoleCourier); err != nil {
		t.Fatalf("expected assigned courier access, got %v", err)
	}
}
