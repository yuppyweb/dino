package helper_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/yuppyweb/dino/helper"
)

type sampleStruct struct{}

func (sampleStruct) Method() {}

type myInt int

type customError struct {
	msg string
}

func (e *customError) Error() string {
	if e == nil {
		return "nil custom error"
	}

	return e.msg
}

type valueError struct {
	msg string
}

func (e valueError) Error() string {
	return e.msg
}

type hiddenError struct {
	err error
}

func valueAny(rv reflect.Value) any {
	if helper.IsNil(rv) {
		return nil
	}

	if !rv.CanInterface() {
		return nil
	}

	return rv.Interface()
}

func valuesToAny(values []reflect.Value) []any {
	converted := make([]any, 0, len(values))

	for _, value := range values {
		converted = append(converted, valueAny(value))
	}

	return converted
}

func assertBool(t *testing.T, got, want bool, fn string) {
	t.Helper()

	if got != want {
		t.Errorf(
			"unexpected %s result:\nGot:  %v\nWant: %v",
			fn,
			got,
			want,
		)
	}
}

func assertError(t *testing.T, got, want error) {
	t.Helper()

	if want == nil {
		if got != nil {
			t.Errorf("unexpected AsError result:\nGot:  %v\nWant: <nil>", got)
		}

		return
	}

	if got == nil {
		t.Errorf("unexpected AsError result:\nGot:  <nil>\nWant: %v", want)

		return
	}

	if !errors.Is(got, want) {
		t.Errorf(
			"unexpected AsError result:\nGot:  %v\nWant: %v",
			got,
			want,
		)
	}
}

func assertAnySlice(t *testing.T, got, want []any, fn string) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		t.Errorf(
			"unexpected %s result:\nGot:  %#v\nWant: %#v",
			fn,
			got,
			want,
		)
	}
}

// TestIsFunction tests that IsFunction reports whether a reflect.Type is a function.
func TestIsFunction(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rt   reflect.Type
		want bool
	}{
		{name: "func", rt: reflect.TypeOf(func() {}), want: true},
		{name: "variadic", rt: reflect.TypeOf(func(...int) {}), want: true},
		{name: "method", rt: reflect.TypeOf(sampleStruct.Method), want: true},
		{name: "int type", rt: reflect.TypeOf(0), want: false},
		{name: "struct type", rt: reflect.TypeOf(sampleStruct{}), want: false},
		{name: "struct pointer type", rt: reflect.TypeOf(&sampleStruct{}), want: false},
		{name: "slice", rt: reflect.TypeOf([]int{}), want: false},
		{name: "error interface", rt: reflect.TypeFor[error](), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.IsFunction(tc.rt), tc.want, "IsFunction")
		})
	}
}

// TestIsVariadicFunction tests that IsVariadicFunction reports whether a type
// is a variadic function.
func TestIsVariadicFunction(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rt   reflect.Type
		want bool
	}{
		{name: "variadic ints", rt: reflect.TypeOf(func(...int) {}), want: true},
		{
			name: "variadic with prefix",
			rt:   reflect.TypeOf(func(string, ...any) {}),
			want: true,
		},
		{name: "regular func", rt: reflect.TypeOf(func() {}), want: false},
		{name: "plain int", rt: reflect.TypeOf(0), want: false},
		{name: "plain struct", rt: reflect.TypeOf(sampleStruct{}), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.IsVariadicFunction(tc.rt), tc.want, "IsVariadicFunction")
		})
	}
}

// TestIsNil tests that IsNil reports whether a reflect.Value is nil or invalid.
func TestIsNil(t *testing.T) {
	t.Parallel()

	var (
		nilPtr     *int
		nilSlice   []int
		nilMap     map[string]int
		nilChan    chan int
		nilFunc    func()
		nilIface   any
		typedNil   any = (*int)(nil)
		nonNilPtr      = new(int)
		emptySlice     = []int{}
		nonNilMap      = map[string]int{}
		nonNilChan     = make(chan int)
		nonNilFunc     = func() {}
		ifaceValue any = 1
	)

	testCases := []struct {
		name string
		rv   reflect.Value
		want bool
	}{
		{name: "invalid", rv: reflect.Value{}, want: true},
		{name: "nil pointer", rv: reflect.ValueOf(nilPtr), want: true},
		{name: "nil slice", rv: reflect.ValueOf(nilSlice), want: true},
		{name: "nil map", rv: reflect.ValueOf(nilMap), want: true},
		{name: "nil chan", rv: reflect.ValueOf(nilChan), want: true},
		{name: "nil func", rv: reflect.ValueOf(nilFunc), want: true},
		{name: "nil interface", rv: reflect.ValueOf(&nilIface).Elem(), want: true},
		{name: "non-nil pointer", rv: reflect.ValueOf(nonNilPtr), want: false},
		{name: "empty slice", rv: reflect.ValueOf(emptySlice), want: false},
		{name: "non-nil map", rv: reflect.ValueOf(nonNilMap), want: false},
		{name: "non-nil chan", rv: reflect.ValueOf(nonNilChan), want: false},
		{name: "non-nil func", rv: reflect.ValueOf(nonNilFunc), want: false},
		{name: "interface value", rv: reflect.ValueOf(&ifaceValue).Elem(), want: false},
		{name: "typed nil interface", rv: reflect.ValueOf(&typedNil).Elem(), want: false},
		{name: "int value", rv: reflect.ValueOf(0), want: false},
		{name: "string value", rv: reflect.ValueOf("value"), want: false},
		{name: "struct value", rv: reflect.ValueOf(sampleStruct{}), want: false},
		{name: "bool", rv: reflect.ValueOf(true), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.IsNil(tc.rv), tc.want, "IsNil")
		})
	}
}

// TestIsStruct tests that IsStruct reports whether a reflect.Type is a struct.
func TestIsStruct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rt   reflect.Type
		want bool
	}{
		{name: "anonymous struct", rt: reflect.TypeOf(struct{}{}), want: true},
		{name: "named struct", rt: reflect.TypeOf(sampleStruct{}), want: true},
		{name: "struct pointer", rt: reflect.TypeOf(&sampleStruct{}), want: false},
		{name: "integer", rt: reflect.TypeOf(0), want: false},
		{name: "int slice", rt: reflect.TypeOf([]int{}), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.IsStruct(tc.rt), tc.want, "IsStruct")
		})
	}
}

// TestIsPointerToStruct tests that IsPointerToStruct reports whether a type
// is a pointer to a struct.
func TestIsPointerToStruct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rt   reflect.Type
		want bool
	}{
		{name: "pointer to named struct", rt: reflect.TypeOf(&sampleStruct{}), want: true},
		{name: "named struct value", rt: reflect.TypeOf(sampleStruct{}), want: false},
		{name: "pointer to pointer", rt: reflect.TypeOf(new(*sampleStruct)), want: false},
		{name: "pointer to int", rt: reflect.TypeOf(new(int)), want: false},
		{name: "numeric int", rt: reflect.TypeOf(0), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.IsPointerToStruct(tc.rt), tc.want, "IsPointerToStruct")
		})
	}
}

// TestIsError tests that IsError reports whether a type is the error interface.
func TestIsError(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rt   reflect.Type
		want bool
	}{
		{name: "error interface type", rt: reflect.TypeFor[error](), want: true},
		{name: "custom error", rt: reflect.TypeOf(&customError{msg: "boom"}), want: false},
		{name: "value error", rt: reflect.TypeOf(valueError{msg: "boom"}), want: false},
		{name: "int kind", rt: reflect.TypeOf(0), want: false},
		{name: "string type", rt: reflect.TypeOf("error"), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.IsError(tc.rt), tc.want, "IsError")
		})
	}
}

// TestAsError tests that AsError extracts an error from a reflect.Value
// when the value has the error interface type.
func TestAsError(t *testing.T) {
	t.Parallel()

	realErr := errors.New("boom")
	typedNil := error((*customError)(nil))

	var (
		nilErr     error
		errValue   = realErr
		typedValue = typedNil
		hidden     = hiddenError{err: realErr}
	)

	testCases := []struct {
		name string
		rv   reflect.Value
		want error
	}{
		{name: "invalid", rv: reflect.Value{}, want: nil},
		{name: "nil error", rv: reflect.ValueOf(&nilErr).Elem(), want: nil},
		{name: "nil pointer", rv: reflect.ValueOf((*int)(nil)), want: nil},
		{name: "real error", rv: reflect.ValueOf(&errValue).Elem(), want: realErr},
		{name: "typed nil error", rv: reflect.ValueOf(&typedValue).Elem(), want: typedNil},
		{name: "int value as error", rv: reflect.ValueOf(0), want: nil},
		{name: "string value as error", rv: reflect.ValueOf("error"), want: nil},
		{name: "unexported field", rv: reflect.ValueOf(hidden).Field(0), want: nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertError(t, helper.AsError(tc.rv), tc.want)
		})
	}
}

// TestCallFunction tests that CallFunction invokes regular and variadic
// functions and returns their results.
func TestCallFunction(t *testing.T) {
	t.Parallel()

	callErr := errors.New("call failed")

	testCases := []struct {
		name string
		fn   any
		args []reflect.Value
		want []any
	}{
		{
			name: "regular",
			fn: func(left, right int) int {
				return left + right
			},
			args: []reflect.Value{
				reflect.ValueOf(2),
				reflect.ValueOf(3),
			},
			want: []any{5},
		},
		{
			name: "variadic",
			fn: func(nums ...int) int {
				sum := 0
				for _, num := range nums {
					sum += num
				}

				return sum
			},
			args: []reflect.Value{
				reflect.ValueOf([]int{1, 2, 3}),
			},
			want: []any{6},
		},
		{
			name: "variadic with prefix",
			fn: func(prefix string, _ ...int) string {
				return prefix
			},
			args: []reflect.Value{
				reflect.ValueOf("sum"),
				reflect.ValueOf([]int{1, 2}),
			},
			want: []any{"sum"},
		},
		{
			name: "no args no result",
			fn:   func() {},
			args: nil,
			want: []any{},
		},
		{
			name: "multiple results",
			fn: func() (int, error) {
				return 7, callErr
			},
			args: nil,
			want: []any{7, callErr},
		},
		{
			name: "nil error result",
			fn: func() error {
				return nil
			},
			args: nil,
			want: []any{nil},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := valuesToAny(helper.CallFunction(reflect.ValueOf(tc.fn), tc.args))
			assertAnySlice(t, got, tc.want, "CallFunction")
		})
	}
}

// TestExistTypeInValues tests that ExistTypeInValues reports whether a type
// is present among the given values.
func TestExistTypeInValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		rt     reflect.Type
		values []reflect.Value
		want   bool
	}{
		{
			name:   "empty values",
			rt:     reflect.TypeOf(0),
			values: nil,
			want:   false,
		},
		{
			name: "found",
			rt:   reflect.TypeOf(0),
			values: []reflect.Value{
				reflect.ValueOf("text"),
				reflect.ValueOf(1),
			},
			want: true,
		},
		{
			name: "missing",
			rt:   reflect.TypeOf(0),
			values: []reflect.Value{
				reflect.ValueOf("text"),
				reflect.ValueOf(true),
			},
			want: false,
		},
		{
			name: "named type mismatch",
			rt:   reflect.TypeOf(myInt(0)),
			values: []reflect.Value{
				reflect.ValueOf(0),
			},
			want: false,
		},
		{
			name: "named type match",
			rt:   reflect.TypeOf(myInt(0)),
			values: []reflect.Value{
				reflect.ValueOf(myInt(1)),
			},
			want: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.ExistTypeInValues(tc.rt, tc.values), tc.want, "ExistTypeInValues")
		})
	}
}

// TestExistEqualTypes tests that ExistEqualTypes reports whether a type slice
// contains duplicate types.
func TestExistEqualTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		types []reflect.Type
		want  bool
	}{
		{name: "empty types", types: nil, want: false},
		{name: "single", types: []reflect.Type{reflect.TypeOf(0)}, want: false},
		{
			name: "unique",
			types: []reflect.Type{
				reflect.TypeOf(0),
				reflect.TypeOf(""),
				reflect.TypeOf(true),
			},
			want: false,
		},
		{
			name: "duplicate in middle",
			types: []reflect.Type{
				reflect.TypeOf(0),
				reflect.TypeOf(""),
				reflect.TypeOf(0),
			},
			want: true,
		},
		{
			name: "duplicate at end",
			types: []reflect.Type{
				reflect.TypeOf(""),
				reflect.TypeOf(0),
				reflect.TypeOf(0),
			},
			want: true,
		},
		{
			name:  "nil types",
			types: []reflect.Type{nil, nil},
			want:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertBool(t, helper.ExistEqualTypes(tc.types), tc.want, "ExistEqualTypes")
		})
	}
}

// TestFilterNilValues tests that FilterNilValues drops nil and invalid values
// and keeps the remaining values in order.
func TestFilterNilValues(t *testing.T) {
	t.Parallel()

	var (
		nilPtr   *int
		nilSlice []int
	)

	emptySlice := []int{}

	testCases := []struct {
		name   string
		values []reflect.Value
		want   []any
	}{
		{
			name:   "empty input",
			values: nil,
			want:   []any{},
		},
		{
			name: "all nil",
			values: []reflect.Value{
				reflect.ValueOf(nilPtr),
				reflect.ValueOf(nilSlice),
				{},
			},
			want: []any{},
		},
		{
			name: "mixed",
			values: []reflect.Value{
				reflect.ValueOf(nilPtr),
				reflect.ValueOf(1),
				reflect.ValueOf(nilSlice),
				reflect.ValueOf("keep"),
			},
			want: []any{1, "keep"},
		},
		{
			name: "empty non-nil slice",
			values: []reflect.Value{
				reflect.ValueOf(emptySlice),
			},
			want: []any{emptySlice},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := valuesToAny(helper.FilterNilValues(tc.values))
			assertAnySlice(t, got, tc.want, "FilterNilValues")
		})
	}
}
