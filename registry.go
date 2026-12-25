package dino

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
)

var (
	// ErrRegistryKeyIsNil is returned by Register when key is nil.
	ErrRegistryKeyIsNil = errors.New("registry key is nil")
	// ErrRegistryKeyTypeIsNil is the error for a registry key whose type
	// is nil.
	ErrRegistryKeyTypeIsNil = errors.New("registry key type is nil")
	// ErrRegistryKeyExists is returned by Register when key is already
	// stored, and by Provide or Factory when the type and tag are
	// already registered.
	ErrRegistryKeyExists = errors.New("registry key already exists")
)

// Registry stores values by key. Register rejects a duplicate key.
// Find reports whether the key is present.
type Registry interface {
	// Register stores val under key. A nil key or an existing key
	// returns an error.
	Register(key any, val any) error
	// Find returns the value stored under key. ok is false when the
	// key is missing.
	Find(key any) (any, bool)
}

// registry is the default Registry implementation. It is safe for
// concurrent Register and Find.
type registry struct {
	// sm stores key-value pairs.
	sm sync.Map
}

// NewRegistry returns an empty in-memory Registry.
func NewRegistry() Registry {
	return &registry{
		sm: sync.Map{},
	}
}

// Register stores val under key. A nil key returns ErrRegistryKeyIsNil.
// An existing key returns ErrRegistryKeyExists. The stored value is not
// replaced.
func (r *registry) Register(key any, val any) error {
	if key == nil {
		return ErrRegistryKeyIsNil
	}

	if _, ok := r.sm.LoadOrStore(key, val); ok {
		return ErrRegistryKeyExists
	}

	return nil
}

// Find returns the value stored under key. ok is false when the key is
// missing.
func (r *registry) Find(key any) (any, bool) {
	return r.sm.Load(key)
}

// RegistryKey is a comparable container key with a stable string form.
type RegistryKey interface {
	String() string
}

// registryKey is the default RegistryKey. Equality uses the type and tag.
type registryKey struct {
	// typ is the dependency type. A nil typ is allowed.
	typ reflect.Type
	// tag is the dependency tag. An empty tag is the default.
	tag string
}

// NewRegistryKey returns a RegistryKey for typ and tag. typ may be nil.
// An empty tag is the default tag.
func NewRegistryKey(typ reflect.Type, tag string) RegistryKey {
	return registryKey{
		typ: typ,
		tag: tag,
	}
}

// String returns the type name, or "nil" when the type is nil. A
// non-empty tag is appended as ":<tag>".
func (k registryKey) String() string {
	typ := "nil"

	if k.typ != nil {
		typ = k.typ.String()
	}

	if k.tag == "" {
		return typ
	}

	return fmt.Sprintf("%s:%s", typ, k.tag)
}
