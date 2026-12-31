package scheduler_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/scheduler"
)

type stubContributor struct {
	called bool
	err    error
}

func (s *stubContributor) RegisterMethods(reg scheduler.MethodRegistrar) error {
	s.called = true
	if s.err != nil {
		return s.err
	}
	return reg.RegisterMethod("demo.ping", "demo", func(ctx context.Context, _ map[string]any) error {
		return nil
	})
}

func TestApplyMethodContributorsRegistersMethods(t *testing.T) {
	eng := scheduler.New(context.Background())
	c := &stubContributor{}
	if err := scheduler.ApplyMethodContributors(eng, nil, c); err != nil {
		t.Fatal(err)
	}
	if !c.called {
		t.Fatal("contributor not called")
	}
	methods := eng.ListMethods()
	if len(methods) != 1 || methods[0].Name != "demo.ping" {
		t.Fatalf("methods = %+v", methods)
	}
}

func TestRegisterMethodRejectsDuplicateNilAndReserved(t *testing.T) {
	eng := scheduler.New(context.Background())
	fn := func(context.Context, map[string]any) error { return nil }
	if err := eng.RegisterMethod("demo.ping", "demo", fn); err != nil {
		t.Fatal(err)
	}
	if err := eng.RegisterMethod("demo.ping", "again", fn); err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("duplicate = %v", err)
	}
	if err := eng.RegisterMethod("demo.nil", "nil", nil); err == nil {
		t.Fatal("nil handler accepted")
	}
	eng.ReserveBuiltin("identity.seal")
	if err := eng.RegisterMethod("identity.seal", "reserved", fn); err == nil {
		t.Fatal("reserved method accepted")
	}
}

func TestTriggerUnknownMethodAndContributorError(t *testing.T) {
	eng := scheduler.New(context.Background())
	if _, err := eng.Trigger(t.Context(), "missing"); err == nil {
		t.Fatal("unknown method triggered")
	}
	want := errors.New("register failed")
	if err := scheduler.ApplyMethodContributors(eng, &stubContributor{err: want}); !errors.Is(err, want) {
		t.Fatalf("contributor error = %v", err)
	}
}
