package di_container

import (
	"fmt"
	"reflect"
	"strings"
)

// CircularDependencyError represents a circular dependency error
type CircularDependencyError struct {
	DependencyChain []string
}

func (e *CircularDependencyError) Error() string {
	return fmt.Sprintf("circular dependency detected: %s", strings.Join(e.DependencyChain, " -> "))
}

// ServiceNotFoundError represents a service not found error
type ServiceNotFoundError struct {
	ServiceType reflect.Type
	ServiceName string
}

func (e *ServiceNotFoundError) Error() string {
	if e.ServiceName != "" {
		return fmt.Sprintf("service with name '%s' not registered", e.ServiceName)
	}
	return fmt.Sprintf("service of type %v not registered", e.ServiceType)
}

// ImplementationNotProvidedError represents missing implementation error
type ImplementationNotProvidedError struct {
	ServiceType reflect.Type
}

func (e *ImplementationNotProvidedError) Error() string {
	return fmt.Sprintf("implementation not provided for service %v", e.ServiceType)
}

// FactoryNotProvidedError represents missing factory error
type FactoryNotProvidedError struct {
	ServiceType reflect.Type
}

func (e *FactoryNotProvidedError) Error() string {
	return fmt.Sprintf("factory function not provided for service %v", e.ServiceType)
}

// ConstructorNotProvidedError represents missing constructor error
type ConstructorNotProvidedError struct {
	ServiceType reflect.Type
}

func (e *ConstructorNotProvidedError) Error() string {
	return fmt.Sprintf("constructor function not provided for service %v", e.ServiceType)
}

// ParameterResolutionError represents constructor parameter resolution error
type ParameterResolutionError struct {
	ParameterIndex int
	ParameterType  reflect.Type
	Cause          error
}

func (e *ParameterResolutionError) Error() string {
	return fmt.Sprintf("failed to resolve parameter %d of type %v for constructor: %v", e.ParameterIndex, e.ParameterType, e.Cause)
}

func (e *ParameterResolutionError) Unwrap() error {
	return e.Cause
}

// ConstructorExecutionError represents constructor execution error
type ConstructorExecutionError struct {
	Cause error
}

func (e *ConstructorExecutionError) Error() string {
	return fmt.Sprintf("constructor returned error: %v", e.Cause)
}

func (e *ConstructorExecutionError) Unwrap() error {
	return e.Cause
}

// ServiceAlreadyRegisteredError represents duplicate service registration error
type ServiceAlreadyRegisteredError struct {
	ServiceName string
}

func (e *ServiceAlreadyRegisteredError) Error() string {
	return fmt.Sprintf("service with name '%s' already registered", e.ServiceName)
}

// ImplementationTypeMismatchError represents type mismatch error
type ImplementationTypeMismatchError struct {
	ImplementationType reflect.Type
	ServiceType        reflect.Type
}

func (e *ImplementationTypeMismatchError) Error() string {
	return fmt.Sprintf("implementation of type %v does not implement interface %v", e.ImplementationType, e.ServiceType)
}

// InvalidConstructorError represents invalid constructor error
type InvalidConstructorError struct {
	ConstructorType reflect.Type
	Reason          string
}

func (e *InvalidConstructorError) Error() string {
	return fmt.Sprintf("invalid constructor: %s (got %v)", e.Reason, e.ConstructorType)
}

// InvalidDecoratorError represents invalid decorator error
type InvalidDecoratorError struct {
	DecoratorType reflect.Type
	ServiceType   reflect.Type
	Reason        string
}

func (e *InvalidDecoratorError) Error() string {
	return fmt.Sprintf("invalid decorator for service %v: %s (got %v)", e.ServiceType, e.Reason, e.DecoratorType)
}
