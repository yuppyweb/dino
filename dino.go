// Package dino provides a small dependency injection container.
//
// Register ready values with Provide, lazy constructors with Factory,
// and fill a struct or call a function with Satisfy. Lookup uses the
// exact type of a value and an optional tag.
package dino

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/yuppyweb/dino/helper"
)

var (
	// ErrOptionNil is returned by New when an option is nil.
	ErrOptionNil = errors.New("option is nil")
	// ErrProvideValueNil is returned by Provide when val is nil,
	// including a typed nil such as a nil pointer.
	ErrProvideValueNil = errors.New("provide value is nil")
	// ErrFactoryValueNil is returned by Factory when fn is nil,
	// including a typed nil function.
	ErrFactoryValueNil = errors.New("factory value is nil")
	// ErrFactoryNotFunction is returned by Factory when fn is not a function.
	ErrFactoryNotFunction = errors.New("factory should be a function")
	// ErrEqualTypes is returned by Factory when two non-error outputs
	// have the same type.
	ErrEqualTypes = errors.New("equal types")
	// ErrInjectSkipTag is returned when a tag is "-", which is reserved
	// for skipping struct field injection.
	ErrInjectSkipTag = errors.New(
		"tag '" + injectSkip + "' is reserved for skipping injection",
	)
	// ErrDuplicateTag is returned when the same tag is passed more than once.
	ErrDuplicateTag = errors.New("duplicate tag")
	// ErrFactoryOutputNotFound is returned by Factory when the function
	// has no non-error outputs, and by resolve when a stored factory
	// produces no values.
	ErrFactoryOutputNotFound = errors.New("factory should return at least one output value")
	// ErrFactoryOutputNotRegistered is returned by Satisfy when a factory
	// returns only nil values.
	ErrFactoryOutputNotRegistered = errors.New("factory output is not registered")
	// ErrFactoryOutputNotEqualType is returned by Satisfy when a factory
	// does not return the requested type among its non-nil outputs.
	ErrFactoryOutputNotEqualType = errors.New("factory output is not equal type to target")
	// ErrSatisfyLocked is returned by Satisfy when another Satisfy call
	// is already running on the same container.
	ErrSatisfyLocked = errors.New("satisfy is locked")
	// ErrTargetNil is returned by Satisfy when target is nil, including
	// a typed nil such as a nil pointer.
	ErrTargetNil = errors.New("target is nil")
	// ErrSatisfyMaxOneTag is returned by Satisfy when more than one tag
	// is passed.
	ErrSatisfyMaxOneTag = errors.New("max one tag is supported")
	// ErrSatisfyExpected is returned by Satisfy when target is neither
	// a pointer to struct nor a function.
	ErrSatisfyExpected = errors.New("expected pointer to struct or function")
	// ErrValueNotReflectValue is returned when a stored provider is not
	// a reflect.Value.
	ErrValueNotReflectValue = errors.New("value is not a reflect.Value")
	// ErrProviderNotFound is returned when a provider is missing after
	// a factory resolve.
	ErrProviderNotFound = errors.New("provider not found")
	// ErrFactoryNotFound is returned when no factory is registered for
	// the requested type and tag.
	ErrFactoryNotFound = errors.New("factory not found")
	// ErrFactoryNotReflectValue is returned when a stored factory is not
	// a reflect.Value.
	ErrFactoryNotReflectValue = errors.New("factory is not a reflect.Value")
	// ErrResolveExpected is returned when a stored factory value is not
	// a function.
	ErrResolveExpected = errors.New("expected function")
	// ErrKeyLocked is returned when resolving a key that is already being
	// resolved, which indicates a factory dependency cycle.
	ErrKeyLocked = errors.New("key is locked")
)

const (
	// injectTagKey is the struct tag used to select a dependency tag
	// or skip injection.
	injectTagKey = "inject"
	// injectSkip is the reserved inject tag that skips a field.
	injectSkip = "-"
	// defaultTag is the tag used when no tags are passed.
	defaultTag = ""
)

// DI is the container interface used to register and resolve dependencies.
//
// Provide stores a ready value. Factory registers a constructor that is
// called on first resolve. Satisfy fills a pointer to struct or invokes
// a function. Lookup uses the exact type and a tag; types are not matched
// by assignability.
type DI interface {
	// Provide registers val under its concrete type and optional tags.
	Provide(val any, tags ...string) error
	// Factory registers fn as a constructor for its non-error output types.
	Factory(fn any, tags ...string) error
	// Satisfy injects dependencies into target or invokes target as a function.
	Satisfy(target any, tags ...string) error
}

// dino is the default DI implementation.
//
// providers stores resolved values. factories stores constructors.
// flights tracks keys currently being resolved so a cycle can be
// detected. satisfying allows only one Satisfy call at a time.
// mutex serializes Provide, Factory, and provider registration.
type dino struct {
	// providers stores resolved values keyed by type and tag.
	providers Registry
	// factories stores constructor functions keyed by output type and tag.
	factories Registry
	// flights is the set of keys currently being resolved.
	flights map[RegistryKey]struct{}
	// satisfying reports whether a Satisfy call is in progress.
	satisfying atomic.Bool
	// mutex protects registration of providers and factories.
	mutex sync.Mutex
}

// New creates a container. Without options, New uses in-memory registries
// for providers and factories.
//
// A nil option returns ErrOptionNil. An option error is wrapped and
// returned. The concrete container type is not exported.
func New(opts ...Option) (DI, error) {
	di := new(dino)

	for _, opt := range opts {
		if opt == nil {
			return nil, ErrOptionNil
		}

		if err := opt(di); err != nil {
			return nil, fmt.Errorf("apply option: %w", err)
		}
	}

	if di.providers == nil {
		di.providers = NewRegistry()
	}

	if di.factories == nil {
		di.factories = NewRegistry()
	}

	di.flights = make(map[RegistryKey]struct{})

	return di, nil
}

// Provide registers val under its concrete type. The type is the dynamic
// type stored in val: an interface value is registered as its concrete
// type, not as the interface.
//
// If tags is empty, the default empty tag is used. Several tags register
// the same value under each tag.
//
// A nil val, including a typed nil such as a nil pointer, returns
// ErrProvideValueNil. The tag "-" returns ErrInjectSkipTag. Repeated
// tags return ErrDuplicateTag. A type and tag that already exist as a
// provider or factory return ErrRegistryKeyExists.
func (di *dino) Provide(val any, tags ...string) error {
	rv := reflect.ValueOf(val)

	if helper.IsNil(rv) {
		return ErrProvideValueNil
	}

	tags, err := normalizeTags(tags)
	if err != nil {
		return fmt.Errorf("normalize tags: %w", err)
	}

	if err := di.registerProviders([]reflect.Value{rv}, tags, true); err != nil {
		return fmt.Errorf("register providers: %w", err)
	}

	return nil
}

// Factory registers fn as a constructor. fn is not called until Satisfy
// needs one of its output types.
//
// fn must be a non-nil function. Outputs whose type is the error
// interface are ignored. A concrete type that implements error is a
// regular output. At least one remaining output is required. Two
// remaining outputs of the same type return ErrEqualTypes. Each
// remaining output type is registered under every tag.
//
// If the factory is registered under several tags, resolving one tag
// caches the result only under that tag. A later lookup of another
// tag calls the factory again.
//
// If tags is empty, the default empty tag is used. The tag "-" returns
// ErrInjectSkipTag. Repeated tags return ErrDuplicateTag. A type and
// tag that already exist as a provider or factory return
// ErrRegistryKeyExists.
//
// A nil fn, including a typed nil function, returns ErrFactoryValueNil.
// A non-function fn returns ErrFactoryNotFunction. A function with only
// error outputs returns ErrFactoryOutputNotFound.
//
// A non-nil error returned by the factory is returned from Satisfy,
// including a typed nil stored in an error result. A factory may call
// Provide or Factory on the same container. A factory that calls
// Satisfy receives ErrSatisfyLocked.
func (di *dino) Factory(fn any, tags ...string) error {
	rv := reflect.ValueOf(fn)

	if helper.IsNil(rv) {
		return ErrFactoryValueNil
	}

	rt := rv.Type()

	if !helper.IsFunction(rt) {
		return ErrFactoryNotFunction
	}

	tags, err := normalizeTags(tags)
	if err != nil {
		return fmt.Errorf("normalize tags: %w", err)
	}

	types := make([]reflect.Type, 0)

	for typ := range rt.Outs() {
		if helper.IsError(typ) {
			continue
		}

		types = append(types, typ)
	}

	if len(types) == 0 {
		return ErrFactoryOutputNotFound
	}

	if helper.ExistEqualTypes(types) {
		return ErrEqualTypes
	}

	if err := di.registerFactory(rv, types, tags); err != nil {
		return fmt.Errorf("register factory: %w", err)
	}

	return nil
}

// Satisfy injects dependencies into target or invokes target as a function.
//
// target must be a pointer to struct or a function. At most one tag is
// allowed. If tags is empty, the default empty tag is used. Only one
// Satisfy may run at a time on the same container.
//
// For a pointer to struct, Satisfy fills exported zero fields. Unexported
// fields, non-zero fields, and fields tagged inject:"-" are left
// unchanged. A non-empty inject tag selects that tag. An empty inject
// tag uses the Satisfy tag. Nested structs are not filled recursively:
// each field is resolved by its exact type. An embedded struct is
// resolved as a field of the embedded type. Fields are assigned only
// after every lookup succeeds.
//
// For a function, Satisfy resolves each argument by exact type and the
// Satisfy tag, then calls the function. A variadic function receives a
// provided slice of the element type. A non-nil error return is returned
// from Satisfy, including a typed nil stored in an error result. Other
// return values are ignored. Only a result whose type is the error
// interface is inspected.
//
// A concurrent Satisfy returns ErrSatisfyLocked. A factory that calls
// Satisfy also receives ErrSatisfyLocked. A nil target, including
// a typed nil pointer, returns ErrTargetNil. More than one tag returns
// ErrSatisfyMaxOneTag. The tag "-" returns ErrInjectSkipTag. Any other
// target type returns ErrSatisfyExpected.
func (di *dino) Satisfy(target any, tags ...string) error {
	if !di.satisfying.CompareAndSwap(false, true) {
		return ErrSatisfyLocked
	}

	defer di.satisfying.Store(false)

	rv := reflect.ValueOf(target)

	if helper.IsNil(rv) {
		return ErrTargetNil
	}

	tags, err := normalizeTags(tags)
	if err != nil {
		return fmt.Errorf("normalize tags: %w", err)
	}

	if len(tags) > 1 {
		return ErrSatisfyMaxOneTag
	}

	rt := rv.Type()

	if helper.IsFunction(rt) {
		if err := di.invoke(rv, tags[0]); err != nil {
			return fmt.Errorf("invoke function: %w", err)
		}

		return nil
	}

	if helper.IsPointerToStruct(rt) {
		if err := di.inject(reflect.Indirect(rv), tags[0]); err != nil {
			return fmt.Errorf("inject value: %w", err)
		}

		return nil
	}

	return fmt.Errorf("for target type %s: %w", rt.Kind(), ErrSatisfyExpected)
}

// registerProviders stores values under each tag. When findFactories is
// true, a key that already exists as a factory is rejected.
func (di *dino) registerProviders(values []reflect.Value, tags []string, findFactories bool) error {
	di.mutex.Lock()
	defer di.mutex.Unlock()

	keyValues := make(map[RegistryKey]reflect.Value, 0)

	for _, value := range values {
		for _, tag := range tags {
			key := NewRegistryKey(value.Type(), tag)

			if err := di.ensureKeyNotRegistered(key, findFactories); err != nil {
				return fmt.Errorf("ensure key not registered: %w", err)
			}

			keyValues[key] = value
		}
	}

	for key, value := range keyValues {
		if err := di.providers.Register(key, value); err != nil {
			return fmt.Errorf("register provider with key %v: %w", key, err)
		}
	}

	return nil
}

// registerFactory stores rv under each output type and tag.
func (di *dino) registerFactory(rv reflect.Value, types []reflect.Type, tags []string) error {
	di.mutex.Lock()
	defer di.mutex.Unlock()

	keys := make([]RegistryKey, 0)

	for _, typ := range types {
		for _, tag := range tags {
			key := NewRegistryKey(typ, tag)

			if err := di.ensureKeyNotRegistered(key, true); err != nil {
				return fmt.Errorf("ensure key not registered: %w", err)
			}

			keys = append(keys, key)
		}
	}

	for _, key := range keys {
		if err := di.factories.Register(key, rv); err != nil {
			return fmt.Errorf("register factory with key %v: %w", key, err)
		}
	}

	return nil
}

// invoke resolves arguments for rv with tag, calls rv, and returns a
// non-nil error produced by the function.
func (di *dino) invoke(rv reflect.Value, tag string) error {
	rt := rv.Type()

	args, err := di.prepare(rt, tag)
	if err != nil {
		return fmt.Errorf("prepare function arguments: %w", err)
	}

	for _, value := range helper.CallFunction(rv, args) {
		if err := helper.AsError(value); err != nil {
			return fmt.Errorf("function returned error: %w", err)
		}
	}

	return nil
}

// injectField is a pending assignment of a resolved value to a struct field.
type injectField struct {
	field reflect.Value
	value reflect.Value
}

// inject fills exported zero fields of rv. Nested structs are not filled
// recursively. Fields are assigned only after every lookup succeeds.
func (di *dino) inject(rv reflect.Value, tag string) error {
	rt := rv.Type()

	injectFields := make([]injectField, 0)

	for idx := range rv.NumField() {
		field := rv.Field(idx)

		// Skip unexported fields
		if !field.CanSet() {
			continue
		}

		// Skip non-zero fields
		if !field.IsZero() {
			continue
		}

		fieldType := field.Type()
		fieldStruct := rt.Field(idx)

		// Get tag
		injectTag := fieldStruct.Tag.Get(injectTagKey)

		if injectTag == injectSkip {
			continue
		}

		if injectTag == "" {
			injectTag = tag
		}

		val, err := di.find(fieldType, injectTag, true)
		if err != nil {
			return fmt.Errorf(
				"find value for field %s with tag '%s': %w",
				fieldStruct.Name,
				injectTag,
				err,
			)
		}

		injectFields = append(injectFields, injectField{
			field: field,
			value: val,
		})
	}

	for _, injectField := range injectFields {
		injectField.field.Set(injectField.value)
	}

	return nil
}

// prepare resolves each input of rt with tag and returns the argument list.
func (di *dino) prepare(rt reflect.Type, tag string) ([]reflect.Value, error) {
	num := rt.NumIn()
	arg := make([]reflect.Value, num)

	for idx := range num {
		rtIn := rt.In(idx)

		val, err := di.find(rtIn, tag, true)
		if err != nil {
			return nil, fmt.Errorf("find argument of type %s: %w", rtIn, err)
		}

		arg[idx] = val
	}

	return arg, nil
}

// find returns the provider for rt and tag. When execResolve is true and
// the provider is missing, find resolves a factory and looks up again.
func (di *dino) find(rt reflect.Type, tag string, execResolve bool) (reflect.Value, error) {
	key := NewRegistryKey(rt, tag)

	if val, ok := di.providers.Find(key); ok {
		rv, ok := val.(reflect.Value)
		if !ok {
			return reflect.ValueOf(nil), fmt.Errorf(
				"find provider with key %v: %w",
				key, ErrValueNotReflectValue,
			)
		}

		return rv, nil
	}

	if !execResolve {
		return reflect.ValueOf(nil), fmt.Errorf(
			"find provider with key %v: %w",
			key, ErrProviderNotFound,
		)
	}

	if err := di.resolve(rt, tag); err != nil {
		return reflect.ValueOf(nil), fmt.Errorf("resolve value with key '%v': %w", key, err)
	}

	return di.find(rt, tag, false)
}

// resolve calls the factory for rt and tag, then caches non-nil outputs
// as providers under that tag. Factory arguments are resolved with the
// same tag. A key already in flights returns a cycle error.
func (di *dino) resolve(rt reflect.Type, tag string) error {
	key := NewRegistryKey(rt, tag)

	if err := di.lockKey(key); err != nil {
		return fmt.Errorf("cycle detected: %w", err)
	}

	defer di.unlockKey(key)

	factory, ok := di.factories.Find(key)
	if !ok {
		return fmt.Errorf("find factory with key %v: %w", key, ErrFactoryNotFound)
	}

	rv, ok := factory.(reflect.Value)
	if !ok {
		return fmt.Errorf("factory with key %v: %w", key, ErrFactoryNotReflectValue)
	}

	rtFactory := rv.Type()

	if !helper.IsFunction(rtFactory) {
		return fmt.Errorf("for target type %s: %w", rtFactory.Kind(), ErrResolveExpected)
	}

	args, err := di.prepare(rtFactory, tag)
	if err != nil {
		return fmt.Errorf("prepare function arguments: %w", err)
	}

	values := make([]reflect.Value, 0)

	for idx, value := range helper.CallFunction(rv, args) {
		if helper.IsError(rtFactory.Out(idx)) && helper.IsNil(value) {
			continue
		}

		if err := helper.AsError(value); err != nil {
			return fmt.Errorf("function returned error: %w", err)
		}

		values = append(values, value)
	}

	if len(values) == 0 {
		return ErrFactoryOutputNotFound
	}

	regValues := helper.FilterNilValues(values)

	if len(regValues) == 0 {
		return ErrFactoryOutputNotRegistered
	}

	if !helper.ExistTypeInValues(rt, regValues) {
		return ErrFactoryOutputNotEqualType
	}

	if err := di.registerProviders(regValues, []string{tag}, false); err != nil {
		return fmt.Errorf("register providers: %w", err)
	}

	return nil
}

// ensureKeyNotRegistered reports whether key is already stored as a
// provider, and as a factory when findFactories is true.
func (di *dino) ensureKeyNotRegistered(key RegistryKey, findFactories bool) error {
	if _, ok := di.providers.Find(key); ok {
		return fmt.Errorf("provider with key %v: %w", key, ErrRegistryKeyExists)
	}

	if !findFactories {
		return nil
	}

	if _, ok := di.factories.Find(key); ok {
		return fmt.Errorf("factory with key %v: %w", key, ErrRegistryKeyExists)
	}

	return nil
}

// isLockedKey reports whether key is currently being resolved.
func (di *dino) isLockedKey(key RegistryKey) bool {
	_, ok := di.flights[key]

	return ok
}

// lockKey marks key as in flight. A key that is already in flight
// returns ErrKeyLocked.
func (di *dino) lockKey(key RegistryKey) error {
	if di.isLockedKey(key) {
		return fmt.Errorf("%w: %v", ErrKeyLocked, key)
	}

	di.flights[key] = struct{}{}

	return nil
}

// unlockKey removes key from the in-flight set.
func (di *dino) unlockKey(key RegistryKey) {
	delete(di.flights, key)
}

// normalizeTags returns tags, or the default empty tag when tags is empty.
// The tag "-" and duplicate tags are rejected.
func normalizeTags(tags []string) ([]string, error) {
	if len(tags) == 0 {
		return []string{defaultTag}, nil
	}

	seen := make(map[string]struct{}, len(tags))

	for _, tag := range tags {
		if tag == injectSkip {
			return nil, ErrInjectSkipTag
		}

		if _, ok := seen[tag]; ok {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateTag, tag)
		}

		seen[tag] = struct{}{}
	}

	return tags, nil
}
