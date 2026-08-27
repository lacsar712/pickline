package app

import (
	"context"
	"errors"
	"testing"

	"github.com/lacsar712/pickline/internal/config"
	"github.com/lacsar712/pickline/internal/model"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	err = a.ValidateMoldDrift(context.Background(), 25.0)
	if err == nil {
		t.Fatal("expected moisture drift violation")
	}
	if !errors.Is(err, model.ErrAcidDrift) {
		t.Fatalf("expected ErrAcidDrift, got %v", err)
	}
}
