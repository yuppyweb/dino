package dino

import (
	"errors"
)

var (
	// ErrProvidersRegistryNil is returned by WithProvidersRegistry when
	// reg is nil.
	ErrProvidersRegistryNil = errors.New("providers registry is nil")
	// ErrFactoriesRegistryNil is returned by WithFactoriesRegistry when
	// reg is nil.
	ErrFactoriesRegistryNil = errors.New("factories registry is nil")
)

// Option configures a container created by New. A nil Option is rejected
// by New.
//
// Option is a function on the unexported container type. Application
// code uses WithProvidersRegistry and WithFactoriesRegistry.
type Option func(*dino) error

// WithProvidersRegistry replaces the default providers registry with reg.
// A nil reg returns ErrProvidersRegistryNil.
//
// The container stores reflect.Value entries under RegistryKey keys.
// A custom registry used with Provide and Satisfy must accept those
// keys and values.
func WithProvidersRegistry(reg Registry) Option {
	return func(di *dino) error {
		if reg == nil {
			return ErrProvidersRegistryNil
		}

		di.providers = reg

		return nil
	}
}

// WithFactoriesRegistry replaces the default factories registry with reg.
// A nil reg returns ErrFactoriesRegistryNil.
//
// The container stores reflect.Value entries under RegistryKey keys.
// A custom registry used with Factory and Satisfy must accept those
// keys and values.
func WithFactoriesRegistry(reg Registry) Option {
	return func(di *dino) error {
		if reg == nil {
			return ErrFactoriesRegistryNil
		}

		di.factories = reg

		return nil
	}
}
