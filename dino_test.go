package dino_test

import (
	"errors"
	"reflect"
	"sync"
	"testing"

	"github.com/yuppyweb/dino"
)

var errRegisterFailed = errors.New("register failed")

type stubRegistry struct {
	mu          sync.Mutex
	data        map[any]any
	registerErr error
	findValue   any
	findOK      bool
	forceFind   bool
}

func newStubRegistry() *stubRegistry {
	return &stubRegistry{
		data: make(map[any]any),
	}
}

func (s *stubRegistry) Register(key, val any) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.registerErr != nil {
		return s.registerErr
	}

	if _, ok := s.data[key]; ok {
		return dino.ErrRegistryKeyExists
	}

	s.data[key] = val

	return nil
}

func (s *stubRegistry) Find(key any) (any, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.forceFind {
		return s.findValue, s.findOK
	}

	val, ok := s.data[key]

	return val, ok
}

func newDI(t *testing.T) dino.DI {
	t.Helper()

	di, err := dino.New()
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}

	return di
}

func newDIWithRegistries(t *testing.T, providers, factories dino.Registry) dino.DI {
	t.Helper()

	opts := make([]dino.Option, 0, 2)
	if providers != nil {
		opts = append(opts, dino.WithProvidersRegistry(providers))
	}

	if factories != nil {
		opts = append(opts, dino.WithFactoriesRegistry(factories))
	}

	di, err := dino.New(opts...)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}

	return di
}

func assertErrorIs(t *testing.T, got, want error) {
	t.Helper()

	if !errors.Is(got, want) {
		t.Errorf("unexpected error:\nGot:  %v\nWant: %v", got, want)
	}
}

// TestProvide_NilValue tests that Provide rejects nil and typed nil values.
func TestProvide_NilValue(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		val  any
	}{
		{name: "nil value", val: nil},
		{name: "typed nil pointer", val: (*optionService)(nil)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := newDI(t).Provide(tc.val)
			assertErrorIs(t, err, dino.ErrProvideValueNil)
		})
	}
}

// TestProvide_AndSatisfy tests that a provided value is injected into a struct.
func TestProvide_AndSatisfy(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	svc := &service{Name: "provided"}

	if err := di.Provide(svc); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Svc != svc {
		t.Errorf("unexpected injected service:\nGot:  %v\nWant: %v", target.Svc, svc)
	}
}

// TestProvide_ExactTypeDoesNotFillInterface tests that Provide of a concrete
// type does not fill a field of an interface type.
func TestProvide_ExactTypeDoesNotFillInterface(t *testing.T) {
	t.Parallel()

	type logger interface {
		Info()
	}

	type consoleLogger struct{}

	di := newDI(t)
	if err := di.Provide(consoleLogger{}); err != nil {
		t.Fatalf("failed to provide logger: %v", err)
	}

	target := struct {
		Log logger
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotFound)
}

// TestProvide_Duplicate tests that Provide rejects a type that is already registered.
func TestProvide_Duplicate(t *testing.T) {
	t.Parallel()

	type service struct{}

	di := newDI(t)
	if err := di.Provide(&service{}); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	err := di.Provide(&service{})
	assertErrorIs(t, err, dino.ErrRegistryKeyExists)
}

// TestProvide_ConflictsWithFactory tests that Provide rejects a type already
// registered by a factory.
func TestProvide_ConflictsWithFactory(t *testing.T) {
	t.Parallel()

	type service struct{}

	di := newDI(t)
	if err := di.Factory(func() *service { return &service{} }); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	err := di.Provide(&service{})
	assertErrorIs(t, err, dino.ErrRegistryKeyExists)
}

// TestProvide_MultipleTags tests that Provide registers the same value under
// several tags.
func TestProvide_MultipleTags(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	svc := &service{Name: "tagged"}

	if err := di.Provide(svc, "alpha", "beta"); err != nil {
		t.Fatalf("failed to provide tagged service: %v", err)
	}

	target := struct {
		Alpha *service `inject:"alpha"`
		Beta  *service `inject:"beta"`
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy tagged target: %v", err)
	}

	if target.Alpha != svc || target.Beta != svc {
		t.Errorf("unexpected tagged services:\nGot:  %#v\nWant: %v", target, svc)
	}
}

// TestProvide_WhitespaceTagIsDistinct tests that a tag with surrounding
// spaces is a different key from the trimmed tag.
func TestProvide_WhitespaceTagIsDistinct(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	if err := di.Provide(&service{Name: "spaced"}, " primary"); err != nil {
		t.Fatalf("failed to provide tagged service: %v", err)
	}

	target := struct {
		Svc *service `inject:"primary"`
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotFound)
}

// TestProvide_SkipTag tests that Provide rejects the reserved skip tag.
func TestProvide_SkipTag(t *testing.T) {
	t.Parallel()

	err := newDI(t).Provide(&optionService{}, "-")
	assertErrorIs(t, err, dino.ErrInjectSkipTag)
}

// TestProvide_DuplicateTag tests that Provide rejects repeated tags.
func TestProvide_DuplicateTag(t *testing.T) {
	t.Parallel()

	err := newDI(t).Provide(&optionService{}, "same", "same")
	assertErrorIs(t, err, dino.ErrDuplicateTag)
}

// TestProvide_RegisterError tests that Provide returns a registry Register error.
func TestProvide_RegisterError(t *testing.T) {
	t.Parallel()

	providers := newStubRegistry()
	providers.registerErr = errRegisterFailed

	err := newDIWithRegistries(t, providers, nil).Provide(&optionService{})
	assertErrorIs(t, err, errRegisterFailed)
}

// TestFactory_InvalidInput tests that Factory rejects invalid factory values.
func TestFactory_InvalidInput(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		fn   any
		want error
	}{
		{name: "nil factory", fn: nil, want: dino.ErrFactoryValueNil},
		{name: "not function", fn: 42, want: dino.ErrFactoryNotFunction},
		{
			name: "only error",
			fn:   func() error { return nil },
			want: dino.ErrFactoryOutputNotFound,
		},
		{
			name: "equal output types",
			fn:   func() (int, int) { return 1, 2 },
			want: dino.ErrEqualTypes,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := newDI(t).Factory(tc.fn)
			assertErrorIs(t, err, tc.want)
		})
	}
}

// TestFactory_SingleOutput tests that a factory result is created on Satisfy
// and reused afterwards.
func TestFactory_SingleOutput(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	calls := 0
	di := newDI(t)

	if err := di.Factory(func() *service {
		calls++

		return &service{Name: "factory"}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	first := struct {
		Svc *service
	}{}
	second := struct {
		Svc *service
	}{}

	if err := di.Satisfy(&first); err != nil {
		t.Fatalf("failed to satisfy first target: %v", err)
	}

	if err := di.Satisfy(&second); err != nil {
		t.Fatalf("failed to satisfy second target: %v", err)
	}

	if first.Svc == nil || first.Svc.Name != "factory" {
		t.Fatalf("unexpected first factory result: %#v", first.Svc)
	}

	if first.Svc != second.Svc {
		t.Errorf("expected factory result to be reused:\nGot:  %v\nWant: %v", second.Svc, first.Svc)
	}

	if calls != 1 {
		t.Errorf("unexpected factory calls:\nGot:  %d\nWant: %d", calls, 1)
	}
}

// TestFactory_MultipleOutputs tests that a factory can register several types.
func TestFactory_MultipleOutputs(t *testing.T) {
	t.Parallel()

	type firstService struct{}

	type secondService struct{}

	di := newDI(t)
	left := &firstService{}
	right := &secondService{}

	if err := di.Factory(func() (*firstService, *secondService) {
		return left, right
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		First  *firstService
		Second *secondService
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.First != left || target.Second != right {
		t.Errorf("unexpected factory outputs:\nGot:  %#v\nWant: %v %v", target, left, right)
	}
}

// TestFactory_WithErrorOutput tests that an error output is ignored during
// registration and a nil error is skipped during resolve.
func TestFactory_WithErrorOutput(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	svc := &service{Name: "with-error"}

	if err := di.Factory(func() (*service, error) {
		return svc, nil
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Svc != svc {
		t.Errorf("unexpected injected service:\nGot:  %v\nWant: %v", target.Svc, svc)
	}
}

type contractValueError struct {
	msg string
}

func (e contractValueError) Error() string {
	return e.msg
}

// TestFactory_ConcreteErrorTypeIsValue tests that a concrete type with an
// Error method is registered as a regular factory output.
func TestFactory_ConcreteErrorTypeIsValue(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	svc := &service{Name: "value-error"}

	if err := di.Factory(func() (*service, contractValueError) {
		return svc, contractValueError{msg: "boom"}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
		Err contractValueError
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Svc != svc {
		t.Errorf("unexpected injected service:\nGot:  %v\nWant: %v", target.Svc, svc)
	}

	if target.Err.msg != "boom" {
		t.Errorf("unexpected injected value error:\nGot:  %v\nWant: %v", target.Err.msg, "boom")
	}
}

// TestFactory_WithDependencies tests that a factory receives provided arguments.
func TestFactory_WithDependencies(t *testing.T) {
	t.Parallel()

	type config struct {
		Name string
	}

	type service struct {
		Name string
	}

	di := newDI(t)
	cfg := &config{Name: "dep"}

	if err := di.Provide(cfg); err != nil {
		t.Fatalf("failed to provide config: %v", err)
	}

	if err := di.Factory(func(c *config) *service {
		return &service{Name: c.Name}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Svc == nil || target.Svc.Name != cfg.Name {
		t.Errorf("unexpected factory result:\nGot:  %#v\nWant name: %s", target.Svc, cfg.Name)
	}
}

// TestFactory_CallsProvide tests that a factory can register a value with Provide.
func TestFactory_CallsProvide(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	if err := di.Factory(func() *service {
		if err := di.Provide("from-factory"); err != nil {
			t.Errorf("failed to provide from factory: %v", err)
		}

		return &service{Name: "ok"}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	provided := struct {
		Name string
	}{}

	if err := di.Satisfy(&provided); err != nil {
		t.Fatalf("failed to satisfy provided value: %v", err)
	}

	if provided.Name != "from-factory" {
		t.Errorf("unexpected provided value:\nGot:  %s\nWant: %s", provided.Name, "from-factory")
	}
}

// TestFactory_MultipleTags tests that a factory is available under several tags.
func TestFactory_MultipleTags(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	wantName := "multi"
	calls := 0

	if err := di.Factory(func() *service {
		calls++

		return &service{Name: wantName}
	}, "one", "two"); err != nil {
		t.Fatalf("failed to register tagged factory: %v", err)
	}

	target := struct {
		One *service `inject:"one"`
		Two *service `inject:"two"`
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy tagged target: %v", err)
	}

	if target.One == nil || target.One.Name != wantName {
		t.Errorf("unexpected first tagged factory result: %#v", target.One)
	}

	if target.Two == nil || target.Two.Name != wantName {
		t.Errorf("unexpected second tagged factory result: %#v", target.Two)
	}

	if calls != 2 {
		t.Errorf("unexpected factory calls:\nGot:  %d\nWant: %d", calls, 2)
	}

	if target.One == target.Two {
		t.Error("expected tagged factory results to be separate instances")
	}
}

// TestFactory_Duplicate tests that Factory rejects a type that is already registered.
func TestFactory_Duplicate(t *testing.T) {
	t.Parallel()

	type service struct{}

	di := newDI(t)
	factory := func() *service { return &service{} }

	if err := di.Factory(factory); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	err := di.Factory(factory)
	assertErrorIs(t, err, dino.ErrRegistryKeyExists)
}

// TestFactory_ConflictsWithProvider tests that Factory rejects a type already provided.
func TestFactory_ConflictsWithProvider(t *testing.T) {
	t.Parallel()

	type service struct{}

	di := newDI(t)
	if err := di.Provide(&service{}); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	err := di.Factory(func() *service { return &service{} })
	assertErrorIs(t, err, dino.ErrRegistryKeyExists)
}

// TestFactory_SkipTag tests that Factory rejects the reserved skip tag.
func TestFactory_SkipTag(t *testing.T) {
	t.Parallel()

	err := newDI(t).Factory(func() *optionService { return &optionService{} }, "-")
	assertErrorIs(t, err, dino.ErrInjectSkipTag)
}

// TestFactory_RegisterError tests that Factory returns a registry Register error.
func TestFactory_RegisterError(t *testing.T) {
	t.Parallel()

	factories := newStubRegistry()
	factories.registerErr = errRegisterFailed

	err := newDIWithRegistries(t, nil, factories).Factory(func() *optionService {
		return &optionService{}
	})
	assertErrorIs(t, err, errRegisterFailed)
}

// TestSatisfy_InvalidTarget tests that Satisfy rejects invalid targets and tags.
func TestSatisfy_InvalidTarget(t *testing.T) {
	t.Parallel()

	type sample struct{}

	testCases := []struct {
		name   string
		target any
		tags   []string
		want   error
	}{
		{name: "nil target", target: nil, want: dino.ErrTargetNil},
		{name: "typed nil pointer", target: (*sample)(nil), want: dino.ErrTargetNil},
		{name: "struct value", target: sample{}, want: dino.ErrSatisfyExpected},
		{name: "int", target: 1, want: dino.ErrSatisfyExpected},
		{name: "pointer to int", target: new(int), want: dino.ErrSatisfyExpected},
		{
			name:   "too many tags",
			target: &sample{},
			tags:   []string{"left", "right"},
			want:   dino.ErrSatisfyMaxOneTag,
		},
		{
			name:   "skip tag",
			target: &sample{},
			tags:   []string{"-"},
			want:   dino.ErrInjectSkipTag,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := newDI(t).Satisfy(tc.target, tc.tags...)
			assertErrorIs(t, err, tc.want)
		})
	}
}

// TestSatisfy_FieldTagAndFallback tests that a field tag overrides the Satisfy
// tag and an empty field tag uses the Satisfy tag.
func TestSatisfy_FieldTagAndFallback(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	primary := &service{Name: "primary"}
	fallback := &service{Name: "fallback"}

	if err := di.Provide(primary, "primary"); err != nil {
		t.Fatalf("failed to provide primary service: %v", err)
	}

	if err := di.Provide(fallback, "session"); err != nil {
		t.Fatalf("failed to provide fallback service: %v", err)
	}

	target := struct {
		Primary  *service `inject:"primary"`
		Fallback *service
	}{}

	if err := di.Satisfy(&target, "session"); err != nil {
		t.Fatalf("failed to satisfy tagged target: %v", err)
	}

	if target.Primary != primary {
		t.Errorf("unexpected primary service:\nGot:  %v\nWant: %v", target.Primary, primary)
	}

	if target.Fallback != fallback {
		t.Errorf("unexpected fallback service:\nGot:  %v\nWant: %v", target.Fallback, fallback)
	}
}

// TestSatisfy_SkipAndNonZeroFields tests that skipped, non-zero, and unexported
// fields are left unchanged.
func TestSatisfy_SkipAndNonZeroFields(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	provided := &service{Name: "provided"}
	existing := &service{Name: "existing"}

	if err := di.Provide(provided); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	target := struct {
		Keep   *service
		Skip   *service `inject:"-"`
		hidden *service
		Filled *service
	}{
		Keep:   existing,
		Filled: provided,
	}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Keep != existing {
		t.Errorf("non-zero field was overwritten:\nGot:  %v\nWant: %v", target.Keep, existing)
	}

	if target.Skip != nil {
		t.Errorf("skipped field was injected: %v", target.Skip)
	}

	if target.hidden != nil {
		t.Errorf("unexported field was injected: %v", target.hidden)
	}

	if target.Filled != provided {
		t.Errorf("unexpected filled field:\nGot:  %v\nWant: %v", target.Filled, provided)
	}
}

// TestSatisfy_EmbeddedStruct tests that an embedded struct is resolved as a
// field of the embedded type.
func TestSatisfy_EmbeddedStruct(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	type Base struct {
		Svc *service
	}

	di := newDI(t)
	if err := di.Provide(&service{Name: "embedded"}); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	target := struct {
		Base
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotFound)

	if target.Svc != nil {
		t.Errorf("embedded field was injected: %v", target.Svc)
	}
}

// TestSatisfy_PrimitiveZeroField tests that a zero primitive field is resolved
// from the container.
func TestSatisfy_PrimitiveZeroField(t *testing.T) {
	t.Parallel()

	di := newDI(t)
	target := struct {
		Port int
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotFound)

	if err := di.Provide(8080); err != nil {
		t.Fatalf("failed to provide port: %v", err)
	}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	if target.Port != 8080 {
		t.Errorf("unexpected injected port:\nGot:  %d\nWant: %d", target.Port, 8080)
	}
}

// TestSatisfy_PartialInjectLeavesFieldsUnchanged tests that fields stay
// unchanged when a later lookup fails.
func TestSatisfy_PartialInjectLeavesFieldsUnchanged(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	if err := di.Provide(&service{Name: "partial"}); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	target := struct {
		Svc  *service
		Port int
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotFound)

	if target.Svc != nil {
		t.Errorf("field was assigned after a later lookup failed: %v", target.Svc)
	}

	if target.Port != 0 {
		t.Errorf("unexpected port:\nGot:  %d\nWant: %d", target.Port, 0)
	}
}

// TestSatisfy_MissingDependency tests that Satisfy fails when a field type
// is not registered.
func TestSatisfy_MissingDependency(t *testing.T) {
	t.Parallel()

	type service struct{}

	target := struct {
		Svc *service
	}{}

	err := newDI(t).Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotFound)
}

// TestSatisfy_InvokeWithoutArgs tests that Satisfy can call a function
// without arguments.
func TestSatisfy_InvokeWithoutArgs(t *testing.T) {
	t.Parallel()

	called := false

	err := newDI(t).Satisfy(func() {
		called = true
	})
	if err != nil {
		t.Fatalf("failed to invoke function: %v", err)
	}

	if !called {
		t.Fatal("expected function to be called")
	}
}

// TestSatisfy_InvokeWithDependencies tests that Satisfy resolves function arguments.
func TestSatisfy_InvokeWithDependencies(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	svc := &service{Name: "invoke"}

	if err := di.Provide(svc); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	var got *service

	err := di.Satisfy(func(s *service) {
		got = s
	})
	if err != nil {
		t.Fatalf("failed to invoke function: %v", err)
	}

	if got != svc {
		t.Errorf("unexpected function argument:\nGot:  %v\nWant: %v", got, svc)
	}
}

// TestSatisfy_InvokeVariadic tests that Satisfy passes a provided slice to a
// variadic function.
func TestSatisfy_InvokeVariadic(t *testing.T) {
	t.Parallel()

	di := newDI(t)
	nums := []int{1, 2, 3}

	if err := di.Provide(nums); err != nil {
		t.Fatalf("failed to provide slice: %v", err)
	}

	var got []int

	err := di.Satisfy(func(values ...int) {
		got = values
	})
	if err != nil {
		t.Fatalf("failed to invoke variadic function: %v", err)
	}

	if !reflect.DeepEqual(got, nums) {
		t.Errorf("unexpected variadic arguments:\nGot:  %v\nWant: %v", got, nums)
	}
}

// TestSatisfy_InvokeReturnsError tests that Satisfy returns an error produced
// by the invoked function.
func TestSatisfy_InvokeReturnsError(t *testing.T) {
	t.Parallel()

	want := errors.New("invoke failed")

	err := newDI(t).Satisfy(func() error {
		return want
	})
	assertErrorIs(t, err, want)
}

type contractTypedNilError struct{}

func (e *contractTypedNilError) Error() string {
	if e == nil {
		return "nil custom error"
	}

	return "custom error"
}

// TestSatisfy_InvokeTypedNilError tests that Satisfy returns a typed nil
// error produced by the invoked function.
func TestSatisfy_InvokeTypedNilError(t *testing.T) {
	t.Parallel()

	err := newDI(t).Satisfy(func() error {
		var typedNil *contractTypedNilError

		return typedNil
	})
	if err == nil {
		t.Fatal("expected typed nil error to be returned")
	}

	assertErrorIs(t, err, (*contractTypedNilError)(nil))
}

// TestSatisfy_InvokeMissingDependency tests that Satisfy fails when a function
// argument is not registered.
func TestSatisfy_InvokeMissingDependency(t *testing.T) {
	t.Parallel()

	err := newDI(t).Satisfy(func(string) {})
	assertErrorIs(t, err, dino.ErrFactoryNotFound)
}

// TestSatisfy_FactoryReturnsError tests that Satisfy returns an error produced
// by a factory.
func TestSatisfy_FactoryReturnsError(t *testing.T) {
	t.Parallel()

	type service struct{}

	want := errors.New("factory failed")
	di := newDI(t)

	if err := di.Factory(func() (*service, error) {
		return nil, want
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, want)
}

// TestSatisfy_FactoryTypedNilError tests that Satisfy returns a typed nil
// error produced by a factory.
func TestSatisfy_FactoryTypedNilError(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	if err := di.Factory(func() (*service, error) {
		var typedNil *contractTypedNilError

		return &service{Name: "typed-nil"}, typedNil
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	err := di.Satisfy(&target)
	if err == nil {
		t.Fatal("expected typed nil factory error to be returned")
	}

	assertErrorIs(t, err, (*contractTypedNilError)(nil))

	if target.Svc != nil {
		t.Errorf("field was assigned after factory error: %v", target.Svc)
	}
}

// TestSatisfy_FactoryErrorRetry tests that Satisfy calls a factory again
// after the factory returns an error.
func TestSatisfy_FactoryErrorRetry(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)
	calls := 0

	if err := di.Factory(func() (*service, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("first fail")
		}

		return &service{Name: "retry"}, nil
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	err := di.Satisfy(&target)
	if err == nil {
		t.Fatal("expected first satisfy to fail")
	}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target after retry: %v", err)
	}

	if calls != 2 {
		t.Errorf("unexpected factory calls:\nGot:  %d\nWant: %d", calls, 2)
	}

	if target.Svc == nil || target.Svc.Name != "retry" {
		t.Errorf("unexpected retry result: %#v", target.Svc)
	}
}

// TestSatisfy_FactoryNilOutput tests that Satisfy fails when a factory returns
// only nil values.
func TestSatisfy_FactoryNilOutput(t *testing.T) {
	t.Parallel()

	type service struct{}

	di := newDI(t)
	if err := di.Factory(func() *service { return nil }); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryOutputNotRegistered)
}

// TestSatisfy_FactoryTypeMismatch tests that Satisfy fails when a factory does
// not return the requested type.
func TestSatisfy_FactoryTypeMismatch(t *testing.T) {
	t.Parallel()

	type firstService struct{}

	type secondService struct{}

	di := newDI(t)
	if err := di.Factory(func() (*firstService, *secondService) {
		return nil, &secondService{}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *firstService
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryOutputNotEqualType)
}

// TestFactory_ConflictsWithProvidedOutput tests that Factory rejects a function
// whose output type is already provided.
func TestFactory_ConflictsWithProvidedOutput(t *testing.T) {
	t.Parallel()

	type firstService struct{}

	type secondService struct{}

	di := newDI(t)
	if err := di.Provide(&secondService{}); err != nil {
		t.Fatalf("failed to provide service: %v", err)
	}

	err := di.Factory(func() (*firstService, *secondService) {
		return &firstService{}, &secondService{}
	})
	assertErrorIs(t, err, dino.ErrRegistryKeyExists)
}

// TestSatisfy_ResolveRegisterError tests that Satisfy returns a providers
// Register error that happens while resolving a factory.
func TestSatisfy_ResolveRegisterError(t *testing.T) {
	t.Parallel()

	providers := newStubRegistry()
	providers.registerErr = errRegisterFailed

	di := newDIWithRegistries(t, providers, nil)
	if err := di.Factory(func() *optionService {
		return &optionService{Name: "register-error"}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *optionService
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, errRegisterFailed)
}

// TestSatisfy_Cycle tests that Satisfy detects a factory dependency cycle.
func TestSatisfy_Cycle(t *testing.T) {
	t.Parallel()

	type firstService struct{}

	type secondService struct{}

	di := newDI(t)

	if err := di.Factory(func(*secondService) *firstService {
		return &firstService{}
	}); err != nil {
		t.Fatalf("failed to register first factory: %v", err)
	}

	if err := di.Factory(func(*firstService) *secondService {
		return &secondService{}
	}); err != nil {
		t.Fatalf("failed to register second factory: %v", err)
	}

	target := struct {
		Svc *firstService
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrKeyLocked)
}

// TestSatisfy_Locked tests that concurrent Satisfy calls return ErrSatisfyLocked.
func TestSatisfy_Locked(t *testing.T) {
	t.Parallel()

	di := newDI(t)
	started := make(chan struct{})
	release := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()

		_ = di.Satisfy(func() {
			close(started)
			<-release
		})
	}()

	<-started

	err := di.Satisfy(func() {})

	close(release)
	wg.Wait()

	assertErrorIs(t, err, dino.ErrSatisfyLocked)
}

// TestSatisfy_FactoryNestedSatisfyLocked tests that a factory that calls
// Satisfy receives ErrSatisfyLocked.
func TestSatisfy_FactoryNestedSatisfyLocked(t *testing.T) {
	t.Parallel()

	type service struct {
		Name string
	}

	di := newDI(t)

	var nestedErr error

	if err := di.Factory(func() *service {
		inner := struct {
			Svc *service
		}{}
		nestedErr = di.Satisfy(&inner)

		return &service{Name: "outer"}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *service
	}{}

	if err := di.Satisfy(&target); err != nil {
		t.Fatalf("failed to satisfy target: %v", err)
	}

	assertErrorIs(t, nestedErr, dino.ErrSatisfyLocked)

	if target.Svc == nil || target.Svc.Name != "outer" {
		t.Errorf("unexpected factory result: %#v", target.Svc)
	}
}

// TestSatisfy_ProviderNotReflectValue tests that Satisfy fails when a stored
// provider is not a reflect.Value.
func TestSatisfy_ProviderNotReflectValue(t *testing.T) {
	t.Parallel()

	providers := newStubRegistry()
	providers.forceFind = true
	providers.findOK = true
	providers.findValue = "not-a-value"

	target := struct {
		Svc *optionService
	}{}

	err := newDIWithRegistries(t, providers, nil).Satisfy(&target)
	assertErrorIs(t, err, dino.ErrValueNotReflectValue)
}

// TestSatisfy_FactoryNotReflectValue tests that Satisfy fails when a stored
// factory is not a reflect.Value.
func TestSatisfy_FactoryNotReflectValue(t *testing.T) {
	t.Parallel()

	factories := newStubRegistry()
	factories.forceFind = true
	factories.findOK = true
	factories.findValue = "not-a-factory"

	target := struct {
		Svc *optionService
	}{}

	err := newDIWithRegistries(t, nil, factories).Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryNotReflectValue)
}

// TestSatisfy_FactoryNotFunction tests that Satisfy fails when a stored factory
// value is not a function.
func TestSatisfy_FactoryNotFunction(t *testing.T) {
	t.Parallel()

	factories := newStubRegistry()
	factories.forceFind = true
	factories.findOK = true
	factories.findValue = reflect.ValueOf(42)

	target := struct {
		Svc *optionService
	}{}

	err := newDIWithRegistries(t, nil, factories).Satisfy(&target)
	assertErrorIs(t, err, dino.ErrResolveExpected)
}

// TestSatisfy_ProviderNotFoundAfterResolve tests that Satisfy fails when resolve
// succeeds but the provider is still missing.
func TestSatisfy_ProviderNotFoundAfterResolve(t *testing.T) {
	t.Parallel()

	providers := newStubRegistry()
	providers.forceFind = true
	providers.findOK = false

	di := newDIWithRegistries(t, providers, nil)
	if err := di.Factory(func() *optionService {
		return &optionService{Name: "resolved"}
	}); err != nil {
		t.Fatalf("failed to register factory: %v", err)
	}

	target := struct {
		Svc *optionService
	}{}

	err := di.Satisfy(&target)
	assertErrorIs(t, err, dino.ErrProviderNotFound)
}

// TestSatisfy_FactoryOnlyNilError tests that resolve fails when a stored factory
// returns only a nil error.
func TestSatisfy_FactoryOnlyNilError(t *testing.T) {
	t.Parallel()

	factories := newStubRegistry()
	key := dino.NewRegistryKey(reflect.TypeOf((*optionService)(nil)), "")

	if err := factories.Register(key, reflect.ValueOf(func() error {
		return nil
	})); err != nil {
		t.Fatalf("failed to seed factory registry: %v", err)
	}

	target := struct {
		Svc *optionService
	}{}

	err := newDIWithRegistries(t, nil, factories).Satisfy(&target)
	assertErrorIs(t, err, dino.ErrFactoryOutputNotFound)
}
