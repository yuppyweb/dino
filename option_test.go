package dino_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/yuppyweb/dino"
)

type optionService struct {
	Name string
}

// TestNew_DefaultRegistries tests that New creates a usable container
// without custom options.
func TestNew_DefaultRegistries(t *testing.T) {
	t.Parallel()

	di := newDI(t)
	svc := &optionService{Name: "default"}

	if err := di.Provide(svc); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	target := struct {
		Svc *optionService
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Svc != svc {
		t.Errorf("unexpected injected service:\nGot:  %v\nWant: %v", target.Svc, svc)
	}
}

// TestNew_NilOption tests that New rejects a nil option.
func TestNew_NilOption(t *testing.T) {
	t.Parallel()

	_, err := dino.New(nil)
	if !errors.Is(err, dino.ErrOptionNil) {
		t.Errorf(
			"unexpected New error:\nGot:  %v\nWant: %v",
			err,
			dino.ErrOptionNil,
		)
	}
}

// TestNew_NilProvidersRegistry tests that WithProvidersRegistry rejects
// a nil registry and New wraps the option error.
func TestNew_NilProvidersRegistry(t *testing.T) {
	t.Parallel()

	_, err := dino.New(dino.WithProvidersRegistry(nil))
	if err == nil {
		t.Fatal("expected error when providing a nil providers registry, got nil")
	}

	if !errors.Is(err, dino.ErrProvidersRegistryNil) {
		t.Errorf(
			"unexpected New error:\nGot:  %v\nWant: %v",
			err,
			dino.ErrProvidersRegistryNil,
		)
	}

	if !strings.Contains(err.Error(), "apply option:") {
		t.Errorf(
			"error message does not contain expected text:\nGot:  %s\nWant to contain: %s",
			err.Error(),
			"apply option:",
		)
	}
}

// TestNew_NilFactoriesRegistry tests that WithFactoriesRegistry rejects
// a nil registry and New wraps the option error.
func TestNew_NilFactoriesRegistry(t *testing.T) {
	t.Parallel()

	_, err := dino.New(dino.WithFactoriesRegistry(nil))
	if err == nil {
		t.Fatal("expected error when providing a nil factories registry, got nil")
	}

	if !errors.Is(err, dino.ErrFactoriesRegistryNil) {
		t.Errorf(
			"unexpected New error:\nGot:  %v\nWant: %v",
			err,
			dino.ErrFactoriesRegistryNil,
		)
	}

	if !strings.Contains(err.Error(), "apply option:") {
		t.Errorf(
			"error message does not contain expected text:\nGot:  %s\nWant to contain: %s",
			err.Error(),
			"apply option:",
		)
	}
}

// TestNew_CustomProvidersRegistry tests that Provide stores values in the
// registry passed through WithProvidersRegistry.
func TestNew_CustomProvidersRegistry(t *testing.T) {
	t.Parallel()

	providers := dino.NewRegistry()

	di, err := dino.New(dino.WithProvidersRegistry(providers))
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}

	svc := &optionService{Name: "custom-provider"}
	if err := di.Provide(svc); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	key := dino.NewRegistryKey(reflect.TypeOf(svc), "")

	got, ok := providers.Find(key)
	if !ok {
		t.Fatal("expected provided value to be stored in custom providers registry")
	}

	rv, ok := got.(reflect.Value)
	if !ok {
		t.Fatalf("expected stored provider to be reflect.Value, got %T", got)
	}

	if rv.Interface() != svc {
		t.Errorf("unexpected stored provider:\nGot:  %v\nWant: %v", rv.Interface(), svc)
	}
}

// TestNew_CustomFactoriesRegistry tests that Factory stores functions in the
// registry passed through WithFactoriesRegistry.
func TestNew_CustomFactoriesRegistry(t *testing.T) {
	t.Parallel()

	factories := dino.NewRegistry()

	di, err := dino.New(dino.WithFactoriesRegistry(factories))
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}

	factory := func() *optionService {
		return &optionService{Name: "custom-factory"}
	}

	if err := di.Factory(factory); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	key := dino.NewRegistryKey(reflect.TypeOf((*optionService)(nil)), "")

	got, ok := factories.Find(key)
	if !ok {
		t.Fatal("expected factory to be stored in custom factories registry")
	}

	rv, ok := got.(reflect.Value)
	if !ok {
		t.Fatalf("expected stored factory to be reflect.Value, got %T", got)
	}

	if rv.Pointer() != reflect.ValueOf(factory).Pointer() {
		t.Error("stored factory does not match the registered function")
	}
}
