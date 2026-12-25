package dino_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/yuppyweb/dino"
)

// TestRegistry_RegisterNilKey tests that Register rejects a nil key.
func TestRegistry_RegisterNilKey(t *testing.T) {
	t.Parallel()

	reg := dino.NewRegistry()

	err := reg.Register(nil, "value")
	if !errors.Is(err, dino.ErrRegistryKeyIsNil) {
		t.Errorf(
			"unexpected Register error:\nGot:  %v\nWant: %v",
			err,
			dino.ErrRegistryKeyIsNil,
		)
	}
}

// TestRegistry_RegisterAndFind tests that Register stores a value and Find
// returns it, while a missing key is reported as not found.
func TestRegistry_RegisterAndFind(t *testing.T) {
	t.Parallel()

	reg := dino.NewRegistry()
	key := dino.NewRegistryKey(reflect.TypeOf(0), "")

	if err := reg.Register(key, 42); err != nil {
		t.Fatalf("failed to register value: %v", err)
	}

	got, ok := reg.Find(key)
	if !ok {
		t.Fatal("expected registered key to be found")
	}

	if got != 42 {
		t.Errorf("unexpected Find result:\nGot:  %v\nWant: %v", got, 42)
	}

	_, ok = reg.Find(dino.NewRegistryKey(reflect.TypeOf(""), ""))
	if ok {
		t.Fatal("expected missing key to be absent")
	}
}

// TestRegistry_RegisterDuplicate tests that Register rejects an existing key.
func TestRegistry_RegisterDuplicate(t *testing.T) {
	t.Parallel()

	reg := dino.NewRegistry()
	key := dino.NewRegistryKey(reflect.TypeOf(""), "dup")

	if err := reg.Register(key, "first"); err != nil {
		t.Fatalf("failed to register value: %v", err)
	}

	err := reg.Register(key, "second")
	if !errors.Is(err, dino.ErrRegistryKeyExists) {
		t.Errorf(
			"unexpected Register error:\nGot:  %v\nWant: %v",
			err,
			dino.ErrRegistryKeyExists,
		)
	}
}

// TestRegistryKey_String tests that registry keys format type and tag.
func TestRegistryKey_String(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		key  dino.RegistryKey
		want string
	}{
		{
			name: "nil type",
			key:  dino.NewRegistryKey(nil, ""),
			want: "nil",
		},
		{
			name: "nil type with tag",
			key:  dino.NewRegistryKey(nil, "primary"),
			want: "nil:primary",
		},
		{
			name: "type without tag",
			key:  dino.NewRegistryKey(reflect.TypeOf(0), ""),
			want: "int",
		},
		{
			name: "type with tag",
			key:  dino.NewRegistryKey(reflect.TypeOf(""), "replica"),
			want: "string:replica",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tc.key.String()
			if got != tc.want {
				t.Errorf(
					"unexpected registry key string:\nGot:  %s\nWant: %s",
					got,
					tc.want,
				)
			}
		})
	}
}
