package service

import "testing"

func TestVerifyCallbackSignature(t *testing.T) {
	svc := &PaymentService{
		config: Config{
			PaymentCallbackSecret: "secret",
		},
	}

	signature := svc.SignCallback("trade-no", "wx-txn", 1000)
	if err := svc.VerifyCallbackSignature("trade-no", "wx-txn", 1000, signature); err != nil {
		t.Fatalf("expected valid signature, got %v", err)
	}
	if err := svc.VerifyCallbackSignature("trade-no", "wx-txn", 1000, "bad-signature"); err == nil {
		t.Fatal("expected invalid signature error")
	}
}
