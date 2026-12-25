// Package helper provides reflect utilities used by the dino container.
// The container treats only the error interface as an error result.
// AsError returns a typed nil stored in an error interface as that error.
package helper

import (
	"reflect"
)

// IsFunction reports whether rt is a function type. rt must be non-nil.
func IsFunction(rt reflect.Type) bool {
	return rt.Kind() == reflect.Func
}

// IsVariadicFunction reports whether rt is a variadic function type.
// rt must be non-nil. A non-function type returns false.
func IsVariadicFunction(rt reflect.Type) bool {
	return IsFunction(rt) && rt.IsVariadic()
}

// IsNil reports whether rv is invalid or a nil pointer, interface, slice,
// map, channel, or function. Other kinds, including structs and numbers,
// return false.
func IsNil(rv reflect.Value) bool {
	if !rv.IsValid() {
		return true
	}

	switch rv.Type().Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
		return rv.IsNil()

	default:
		return false
	}
}

// IsStruct reports whether rt is a struct type. rt must be non-nil.
func IsStruct(rt reflect.Type) bool {
	return rt.Kind() == reflect.Struct
}

// IsPointerToStruct reports whether rt is a pointer to a struct.
// rt must be non-nil. A non-pointer or a pointer to a non-struct
// returns false.
func IsPointerToStruct(rt reflect.Type) bool {
	return rt.Kind() == reflect.Pointer && IsStruct(rt.Elem())
}

// IsError reports whether rt is the error interface type.
// A nil rt is not the error type and returns false.
// A concrete type that implements error returns false.
func IsError(rt reflect.Type) bool {
	return rt == reflect.TypeFor[error]()
}

// AsError returns the error stored in rv when rv has the error interface
// type. A nil, invalid, unexported, or non-error value returns nil.
// A typed nil error stored in an error interface is returned as that
// typed nil error.
func AsError(rv reflect.Value) error {
	if IsNil(rv) || !rv.CanInterface() {
		return nil
	}

	if IsError(rv.Type()) {
		err, _ := rv.Interface().(error)

		return err
	}

	return nil
}

// CallFunction calls rv with args and returns the results. A variadic
// function is called with CallSlice, so the last argument must be a
// slice of the variadic element type. rv must be a function.
func CallFunction(rv reflect.Value, args []reflect.Value) []reflect.Value {
	if IsVariadicFunction(rv.Type()) {
		return rv.CallSlice(args)
	}

	return rv.Call(args)
}

// ExistTypeInValues reports whether any value has exact type rt.
// Assignable types are not treated as equal.
func ExistTypeInValues(rt reflect.Type, values []reflect.Value) bool {
	for _, value := range values {
		if value.Type() == rt {
			return true
		}
	}

	return false
}

// ExistEqualTypes reports whether types contains the same type more than
// once. An empty or single-element slice returns false.
func ExistEqualTypes(types []reflect.Type) bool {
	seen := make(map[reflect.Type]struct{}, len(types))

	for _, typ := range types {
		if _, ok := seen[typ]; ok {
			return true
		}

		seen[typ] = struct{}{}
	}

	return false
}

// FilterNilValues returns the values that are not nil, in the original
// order. Invalid values are dropped. The returned slice is never nil.
func FilterNilValues(values []reflect.Value) []reflect.Value {
	filtered := make([]reflect.Value, 0)

	for _, value := range values {
		if IsNil(value) {
			continue
		}

		filtered = append(filtered, value)
	}

	return filtered
}
