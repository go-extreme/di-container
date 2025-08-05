package container

import (
	"context"
	"fmt"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Lifecycle represents the lifecycle of a service
type Lifecycle int

const (
	// Singleton creates a single instance of the service
	Singleton Lifecycle = iota + 1
	// Transient creates a new instance of the service every time it's requested
	Transient
	// Scoped creates a new instance of the service for each scope
	Scoped
	// Factory creates a new instance of the service using a factory function
	Factory
	// Lazy creates a new instance of the service only when it's first requested
	Lazy
)

var readableLifeCycles = map[Lifecycle]string{
	0:         "Unknown",
	Singleton: "Singleton",
	Transient: "Transient",
	Scoped:    "Scoped",
	Factory:   "Factory",
	Lazy:      "Lazy",
}

var Instance Container

// ServiceDescriptor represents a service descriptor
type ServiceDescriptor struct {
	ServiceType     reflect.Type
	ServiceName     string
	Implementation  interface{}
	Lifecycle       Lifecycle
	Factory         FactoryFunc
	Instance        interface{}
	Tags            []string
	ConstructorFunc interface{}
	mutex           sync.RWMutex
	CreatedAt       time.Time
	AccessCount     int64
	OnActivate      []ActivationFunc
	OnDeactivate    []DeactivationFunc
	Metadata        map[string]interface{}
}

// FactoryFunc represents a factory function
type FactoryFunc func(c Container) (interface{}, error)

// ActivationFunc represents a function called when a service is activated
type ActivationFunc func(instance interface{}) error

// DeactivationFunc represents a function called when a service is deactivated
type DeactivationFunc func(instance interface{}) error

// Container represents a container
type Container interface {
	// Registration methods
	RegisterSingleton(serviceType interface{}, implementation interface{}) error
	RegisterTransient(serviceType interface{}, implementation interface{}) error
	RegisterScoped(serviceType interface{}, implementation interface{}) error
	RegisterFactory(serviceType interface{}, factory FactoryFunc) error
	RegisterLazy(serviceType interface{}, implementation interface{}) error

	// Named registration methods
	RegisterSingletonWithName(name string, serviceType interface{}, implementation interface{}) error
	RegisterTransientWithName(name string, serviceType interface{}, implementation interface{}) error
	RegisterScopedWithName(name string, serviceType interface{}, implementation interface{}) error
	RegisterFactoryWithName(name string, serviceType interface{}, factory FactoryFunc) error
	RegisterLazyWithName(name string, serviceType interface{}, implementation interface{}) error
	// Names
	DefaultName(serviceName interface{}) string

	// Constructor registration methods
	RegisterConstructor(serviceType interface{}, constructor interface{}) error
	RegisterConstructorWithName(name string, serviceType interface{}, constructor interface{}) error

	// Resolution methods
	Resolve(serviceType interface{}) (interface{}, error)
	ResolveWithContext(ctx context.Context, serviceType interface{}) (interface{}, error)
	ResolveByName(name string) (interface{}, error)
	ResolveByNameWithContext(ctx context.Context, name string) (interface{}, error)
	ResolveAll(serviceType interface{}) ([]interface{}, error)

	// Tagging methods
	AddTag(serviceType interface{}, tag string) error
	AddTagByName(name string, tag string) error
	GetByTag(tag string) ([]interface{}, error)

	// Scope methods
	CreateScope() Scope
	GetScopes() map[string]Scope

	// Lifecycle methods
	Dispose()

	// Utility methods
	PrettyPrint()
	GetInstanceInfo(serviceType interface{}) (InstanceInfo, error)
	GetRegisteredServices() []*ServiceDescriptor
	HasService(serviceType interface{}) bool
	HasServiceWithName(name string) bool

	// Decorator methods
	AddDecorator(serviceType interface{}, decorator interface{}) error
	AddDecoratorByName(name string, decorator interface{}) error

	// Event methods
	OnActivation(serviceType interface{}, callback ActivationFunc) error
	OnDeactivation(serviceType interface{}, callback DeactivationFunc) error

	// Configuration methods
	Configure(config ContainerConfig) error
}

// ContainerConfig represents container configuration
type ContainerConfig struct {
	EnableAutoWiring         bool
	EnableCircularDetection  bool
	DefaultLifecycle         Lifecycle
	MaxRecursionDepth        int
	EnableMetrics            bool
	EnableValidation         bool
	ValidationRules          []ValidationRule
	EnableServiceReplacement bool
	EnableEventSystem        bool
	DefaultScope             string
	EnableLazyLoading        bool
	EnableProxyGeneration    bool
	EnableServiceLocator     bool
}

// ValidationRule represents a validation rule
type ValidationRule struct {
	ServiceType reflect.Type
	Validator   func(instance interface{}) error
}

// Scope represents a scope
type Scope interface {
	Resolve(serviceType interface{}) (interface{}, error)
	ResolveByName(name string) (interface{}, error)
	ResolveWithContext(ctx context.Context, serviceType interface{}) (interface{}, error)
	ResolveByNameWithContext(ctx context.Context, name string) (interface{}, error)
	ResolveAll(serviceType interface{}) ([]interface{}, error)
	Dispose()

	PrettyPrint()
	GetInstanceInfo(serviceType interface{}) (InstanceInfo, error)
	GetParent() Container
	GetInstances() map[string]interface{}
	GetId() string
}

// DIContainer represents a DI container
type DIContainer struct {
	services         map[reflect.Type][]*ServiceDescriptor
	servicesByName   map[string]*ServiceDescriptor
	scopes           map[string]Scope
	mutex            sync.RWMutex
	config           ContainerConfig
	decorators       map[reflect.Type][]interface{}
	decoratorsByName map[string][]interface{}
	eventListeners   map[string][]func(event Event)
}

// resolutionContext represents a context for service resolution
// This allows each resolution operation to have its own stack
type resolutionContext struct {
	stack []string
}

// resolutionContextKey is a key for the resolution context in the context
type resolutionContextKey struct{}

// Event represents a container event
type Event struct {
	Type      string
	ServiceID string
	Data      interface{}
	Timestamp time.Time
}

// InstanceInfo represents instance information
type InstanceInfo struct {
	Address      string
	Type         reflect.Type
	Value        interface{}
	Dependencies []InstanceInfo
	CreatedAt    time.Time
	AccessCount  int64
	Metadata     map[string]interface{}
}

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

// DefaultContainerConfig returns the default container configuration
func DefaultContainerConfig() ContainerConfig {
	return ContainerConfig{
		EnableAutoWiring:         true,
		EnableCircularDetection:  true,
		DefaultLifecycle:         Singleton,
		MaxRecursionDepth:        100,
		EnableMetrics:            true,
		EnableValidation:         true,
		EnableServiceReplacement: true,
		EnableEventSystem:        true,
		DefaultScope:             "default",
		EnableLazyLoading:        true,
		EnableProxyGeneration:    false,
		EnableServiceLocator:     false,
	}
}

// NewContainer returns a new container
func NewContainer() Container {
	return NewContainerWithConfig(DefaultContainerConfig())
}

// NewContainerWithConfig returns a new container with the specified configuration
func NewContainerWithConfig(config ContainerConfig) Container {
	container := &DIContainer{
		services:         make(map[reflect.Type][]*ServiceDescriptor),
		servicesByName:   make(map[string]*ServiceDescriptor),
		scopes:           make(map[string]Scope),
		config:           config,
		decorators:       make(map[reflect.Type][]interface{}),
		decoratorsByName: make(map[string][]interface{}),
		eventListeners:   make(map[string][]func(event Event)),
	}

	Instance = container
	return container
}

// Push adds an element to the stack
func (rc *resolutionContext) push(item string) {
	rc.stack = append(rc.stack, item)
}

// Pop removes the last element from the stack and returns it
func (rc *resolutionContext) pop() (string, bool) {
	if len(rc.stack) == 0 {
		return "", false
	}
	last := rc.stack[len(rc.stack)-1]
	rc.stack = rc.stack[:len(rc.stack)-1]
	return last, true
}

// Contains checks if the stack contains a specific item
func (rc *resolutionContext) contains(item string) bool {
	for _, v := range rc.stack {
		if v == item {
			return true
		}
	}
	return false
}

// GetCopy returns a copy of the stack for read-only usage
func (rc *resolutionContext) getCopy() []string {
	cp := make([]string, len(rc.stack))
	copy(cp, rc.stack)
	return cp
}

// getResolutionContext retrieves or creates a resolution context from the context
func getResolutionContext(ctx context.Context) *resolutionContext {
	if rc, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); ok {
		return rc
	}
	return &resolutionContext{stack: make([]string, 0)}
}

// withResolutionContext creates a new context with the resolution context
func withResolutionContext(ctx context.Context, rc *resolutionContext) context.Context {
	return context.WithValue(ctx, resolutionContextKey{}, rc)
}

// isCircularDependency checks if a service is already in the resolution stack
func (c *DIContainer) isCircularDependency(ctx context.Context, serviceID string) bool {
	// Get or create resolution context
	rc := getResolutionContext(ctx)
	return rc.contains(serviceID)
}

// checkCircularDep checks for circular dependencies using the context-specific stack
// Modified to properly handle circular dependencies
func (c *DIContainer) checkCircularDep(ctx context.Context, descriptor *ServiceDescriptor) (context.Context, error) {
	// Check for circular dependencies
	if c.config.EnableCircularDetection {
		serviceID := getServiceID(descriptor)

		rc := getResolutionContext(ctx)

		if rc.contains(serviceID) {
			return ctx, &CircularDependencyError{DependencyChain: append(rc.getCopy(), serviceID)}
		}

		// Create a new resolution context with the service pushed to the stack
		newRC := &resolutionContext{stack: make([]string, len(rc.stack)+1)}
		copy(newRC.stack, rc.stack)
		newRC.stack[len(rc.stack)] = serviceID

		// Return a new context with the updated resolution context
		return withResolutionContext(ctx, newRC), nil
	}

	return ctx, nil
}

func (c *DIContainer) GetScopes() map[string]Scope {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.scopes
}

func (c *DIContainer) DefaultName(serviceType interface{}) string {
	reflected, ok := serviceType.(reflect.Type)

	if ok {
		return strings.Replace(reflected.String(), "*", "", 1)
	}

	return strings.Replace(reflect.TypeOf(serviceType).String(), "*", "", 1)
}

// RegisterSingleton registers a singleton service
func (c *DIContainer) RegisterSingleton(serviceType interface{}, implementation interface{}) error {
	return c.register(c.DefaultName(serviceType), serviceType, implementation, Singleton, nil, nil)
}

// RegisterTransient registers a transient service
func (c *DIContainer) RegisterTransient(serviceType interface{}, implementation interface{}) error {
	return c.register(c.DefaultName(serviceType), serviceType, implementation, Transient, nil, nil)
}

// RegisterScoped registers a scoped service
func (c *DIContainer) RegisterScoped(serviceType interface{}, implementation interface{}) error {
	return c.register(c.DefaultName(serviceType), serviceType, implementation, Scoped, nil, nil)
}

// RegisterFactory registers a factory service
func (c *DIContainer) RegisterFactory(serviceType interface{}, factory FactoryFunc) error {
	return c.register(c.DefaultName(serviceType), serviceType, nil, Factory, factory, nil)
}

// RegisterLazy registers a lazy service
func (c *DIContainer) RegisterLazy(serviceType interface{}, implementation interface{}) error {
	return c.register(c.DefaultName(serviceType), serviceType, implementation, Lazy, nil, nil)
}

// RegisterSingletonWithName registers a named singleton service
func (c *DIContainer) RegisterSingletonWithName(name string, serviceType interface{}, implementation interface{}) error {
	return c.register(name, serviceType, implementation, Singleton, nil, nil)
}

// RegisterTransientWithName registers a named transient service
func (c *DIContainer) RegisterTransientWithName(name string, serviceType interface{}, implementation interface{}) error {
	return c.register(name, serviceType, implementation, Transient, nil, nil)
}

// RegisterScopedWithName registers a named scoped service
func (c *DIContainer) RegisterScopedWithName(name string, serviceType interface{}, implementation interface{}) error {
	return c.register(name, serviceType, implementation, Scoped, nil, nil)
}

// RegisterFactoryWithName registers a named factory service
func (c *DIContainer) RegisterFactoryWithName(name string, serviceType interface{}, factory FactoryFunc) error {
	return c.register(name, serviceType, nil, Factory, factory, nil)
}

// RegisterLazyWithName registers a named lazy service
func (c *DIContainer) RegisterLazyWithName(name string, serviceType interface{}, implementation interface{}) error {
	return c.register(name, serviceType, implementation, Lazy, nil, nil)
}

// RegisterConstructor registers a service with a constructor function
func (c *DIContainer) RegisterConstructor(serviceType interface{}, constructor interface{}) error {
	return c.register(c.DefaultName(serviceType), serviceType, nil, Singleton, nil, constructor)
}

// RegisterConstructorWithName registers a named service with a constructor function
func (c *DIContainer) RegisterConstructorWithName(name string, serviceType interface{}, constructor interface{}) error {
	return c.register(name, serviceType, nil, Singleton, nil, constructor)
}

func (c *DIContainer) register(name string, serviceType interface{}, implementation interface{}, lifecycle Lifecycle, factory FactoryFunc, constructor interface{}) error {
	c.mutex.Lock()

	var serviceTypeReflect reflect.Type

	// Handle different ways of providing serviceType
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	// Validate implementation is assignable to service type for non-factory registrations
	if factory == nil && constructor == nil {
		if implementation != nil {
			implType := reflect.TypeOf(implementation)

			if implType.Kind() == reflect.Ptr && implType.Elem().Kind() == reflect.Interface {
				implType = implType.Elem()
			}

			if !implType.AssignableTo(serviceTypeReflect) {
				if serviceTypeReflect.Kind() == reflect.Interface {
					if implType.Kind() == reflect.Ptr && implType.Elem().Implements(serviceTypeReflect) {
						// OK
					} else if implType.Implements(serviceTypeReflect) {
						// OK
					} else if implType.Comparable() || implType.Kind() == reflect.Ptr {

					}
				} else {
					//return fmt.Errorf("implementation of type %v does not implement interface %v", implType, serviceTypeReflect)
				}
			} else {
				if implType.Kind() == reflect.Ptr && implType.Elem().AssignableTo(serviceTypeReflect) {
					// OK
				} else if implType.AssignableTo(serviceTypeReflect) {
					// OK
				} else {
					return fmt.Errorf("implementation of type %v is not assignable to service type %v", implType, serviceTypeReflect)
				}
			}
		}
	} else {

		// implementation is nil \u2014 ensure it's still valid for the given type
		if serviceTypeReflect == nil {
			return fmt.Errorf("cannot register nil implementation without serviceType")
		}

		// It's safe to assign a nil to interface or pointer type
		if serviceTypeReflect.Kind() != reflect.Interface && serviceTypeReflect.Kind() != reflect.Ptr {
			return fmt.Errorf("nil implementation is only allowed for pointer or interface types, got: %v", serviceTypeReflect.Kind())
		}
	}

	// Validate constructor function
	if constructor != nil {
		constructorType := reflect.TypeOf(constructor)
		if constructorType.Kind() != reflect.Func {
			return fmt.Errorf("constructor must be a function, got %v", constructorType)
		}

		// Check if constructor returns at least one value
		if constructorType.NumOut() < 1 {
			return fmt.Errorf("constructor must return at least one value")
		}

		// Check if first return value is assignable to service type
		if !constructorType.Out(0).AssignableTo(serviceTypeReflect) {
			return fmt.Errorf("constructor's first return value must be assignable to service type %v, got %v",
				serviceTypeReflect, constructorType.Out(0))
		}

		// Check if last return value is error (if more than one return value)
		if constructorType.NumOut() > 1 && !constructorType.Out(constructorType.NumOut()-1).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
			return fmt.Errorf("constructor's last return value must be error if it returns more than one value")
		}
	}

	descriptor := &ServiceDescriptor{
		ServiceType:     serviceTypeReflect,
		ServiceName:     name,
		Implementation:  implementation,
		Instance:        implementation,
		Lifecycle:       lifecycle,
		Factory:         factory,
		ConstructorFunc: constructor,
		CreatedAt:       time.Now(),
		Tags:            make([]string, 0),
		OnActivate:      make([]ActivationFunc, 0),
		OnDeactivate:    make([]DeactivationFunc, 0),
		Metadata:        make(map[string]interface{}),
	}

	c.mutex.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)

	err := c.injectDependencies(ctx, reflect.ValueOf(descriptor.Instance), descriptor.ServiceType)

	defer cancel()

	if err != nil {
		return err
	}

	c.mutex.Lock()

	// Register by type
	if _, exists := c.services[serviceTypeReflect]; !exists {
		c.services[serviceTypeReflect] = make([]*ServiceDescriptor, 0)
	}
	c.services[serviceTypeReflect] = append(c.services[serviceTypeReflect], descriptor)

	// Register by name if provided
	if name != "" {
		if c.config.EnableServiceReplacement {
			// Replace existing service with same name
			c.servicesByName[name] = descriptor
		} else {
			// Check if service with same name already exists
			if _, exists := c.servicesByName[name]; exists {
				return fmt.Errorf("service with name '%s' already registered", name)
			}
			c.servicesByName[name] = descriptor
		}
	}

	c.mutex.Unlock()

	// Emit registration event
	if c.config.EnableEventSystem {
		c.emitEvent(Event{
			Type:      "ServiceRegistered",
			ServiceID: name,
			Data:      descriptor,
			Timestamp: time.Now(),
		})
	}

	return nil
}

// Resolve resolves a service
// Modified to properly handle circular dependencies
func (c *DIContainer) Resolve(serviceType interface{}) (interface{}, error) {
	ctx := context.Background()
	ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	return c.ResolveWithContext(ctx, serviceType)
}

// ResolveWithContext resolves a service with context
func (c *DIContainer) ResolveWithContext(ctx context.Context, serviceType interface{}) (interface{}, error) {
	// Create initial resolution context if not present
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	c.mutex.RLock()

	if ctx.Err() != nil {
		c.mutex.RUnlock()
		return nil, ctx.Err()
	}

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	descriptors, exists := c.services[serviceTypeReflect]

	if !exists || len(descriptors) == 0 {
		c.mutex.RUnlock()
		return nil, &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	// Use the first descriptor by default
	descriptor := descriptors[0]
	c.mutex.RUnlock()

	// Check for circular dependencies - this now returns a new context
	newCtx, err := c.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	// Use the new context for further operations
	instance, err := c.createInstance(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	// Apply decorators if any
	c.mutex.RLock()
	decorators, hasDecorators := c.decorators[serviceTypeReflect]
	c.mutex.RUnlock()

	if hasDecorators && len(decorators) > 0 {
		for _, decorator := range decorators {
			decoratorFunc := reflect.ValueOf(decorator)
			if decoratorFunc.Kind() != reflect.Func {
				continue
			}

			results := decoratorFunc.Call([]reflect.Value{reflect.ValueOf(instance)})
			if len(results) > 0 {
				instance = results[0].Interface()
			}
		}
	}

	// Emit resolution event
	if c.config.EnableEventSystem {
		c.emitEvent(Event{
			Type:      "ServiceResolved",
			ServiceID: descriptor.ServiceName,
			Data:      instance,
			Timestamp: time.Now(),
		})
	}

	return instance, nil
}

// ResolveByName resolves a service by name
func (c *DIContainer) ResolveByName(name string) (interface{}, error) {
	return c.ResolveByNameWithContext(context.Background(), name)
}

// ResolveByNameWithContext resolves a service by name with context
func (c *DIContainer) ResolveByNameWithContext(ctx context.Context, name string) (interface{}, error) {
	// Create initial resolution context if not present
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	c.mutex.RLock()
	descriptor, exists := c.servicesByName[name]
	c.mutex.RUnlock()

	if !exists {
		return nil, &ServiceNotFoundError{ServiceName: name}
	}

	// Check for circular dependencies - this now returns a new context
	newCtx, err := c.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	// Use the new context for further operations
	instance, err := c.createInstance(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	// Apply decorators if any
	c.mutex.RLock()
	decorators, hasDecorators := c.decoratorsByName[name]
	c.mutex.RUnlock()

	if hasDecorators && len(decorators) > 0 {
		for _, decorator := range decorators {
			decoratorFunc := reflect.ValueOf(decorator)
			if decoratorFunc.Kind() != reflect.Func {
				continue
			}

			results := decoratorFunc.Call([]reflect.Value{reflect.ValueOf(instance)})
			if len(results) > 0 {
				instance = results[0].Interface()
			}
		}
	}

	// Emit resolution event
	if c.config.EnableEventSystem {
		c.emitEvent(Event{
			Type:      "ServiceResolved",
			ServiceID: name,
			Data:      instance,
			Timestamp: time.Now(),
		})
	}

	return instance, nil
}

// ResolveAll resolves all services of a given type
func (c *DIContainer) ResolveAll(serviceType interface{}) ([]interface{}, error) {
	ctx := context.Background()

	// Create initial resolution context
	ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})

	c.mutex.RLock()

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	descriptors, exists := c.services[serviceTypeReflect]
	c.mutex.RUnlock()

	if !exists || len(descriptors) == 0 {
		return []interface{}{}, nil
	}

	instances := make([]interface{}, 0, len(descriptors))
	for _, descriptor := range descriptors {
		// Create a new context for each resolution to avoid stack contamination
		newCtx, err := c.checkCircularDep(ctx, descriptor)
		if err != nil {
			return nil, err
		}

		instance, err := c.createInstance(newCtx, descriptor)
		if err != nil {
			return nil, err
		}
		instances = append(instances, instance)
	}

	return instances, nil
}

// AddTag adds a tag to a service
func (c *DIContainer) AddTag(serviceType interface{}, tag string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		return &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	// Add tag to all descriptors of this type
	for _, descriptor := range descriptors {
		// Check if tag already exists
		for _, existingTag := range descriptor.Tags {
			if existingTag == tag {
				return nil // Tag already exists
			}
		}
		descriptor.Tags = append(descriptor.Tags, tag)
	}

	return nil
}

// AddTagByName adds a tag to a service by name
func (c *DIContainer) AddTagByName(name string, tag string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	descriptor, exists := c.servicesByName[name]
	if !exists {
		return &ServiceNotFoundError{ServiceName: name}
	}

	// Check if tag already exists
	for _, existingTag := range descriptor.Tags {
		if existingTag == tag {
			return nil // Tag already exists
		}
	}
	descriptor.Tags = append(descriptor.Tags, tag)

	return nil
}

// GetByTag returns all services with a given tag
func (c *DIContainer) GetByTag(tag string) ([]interface{}, error) {
	ctx := context.Background()
	ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})

	c.mutex.RLock()

	// Create a copy of the descriptors to avoid holding the lock during instance creation
	var taggedDescriptors []*ServiceDescriptor

	// Find all services with the given tag
	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			for _, serviceTag := range descriptor.Tags {
				if serviceTag == tag {
					taggedDescriptors = append(taggedDescriptors, descriptor)
					break
				}
			}
		}
	}

	c.mutex.RUnlock()

	// Create instances for all tagged services
	services := make([]interface{}, 0, len(taggedDescriptors))
	for _, descriptor := range taggedDescriptors {
		// Create a new context for each resolution to avoid stack contamination
		newCtx, err := c.checkCircularDep(ctx, descriptor)
		if err != nil {
			return nil, err
		}

		instance, err := c.createInstance(newCtx, descriptor)
		if err != nil {
			return nil, err
		}
		services = append(services, instance)
	}

	return services, nil
}

// AddDecorator adds a decorator to a service
func (c *DIContainer) AddDecorator(serviceType interface{}, decorator interface{}) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	// Validate decorator is a function
	decoratorType := reflect.TypeOf(decorator)
	if decoratorType.Kind() != reflect.Func {
		return fmt.Errorf("decorator must be a function, got %v", decoratorType)
	}

	// Check if decorator accepts and returns the service type
	if decoratorType.NumIn() != 1 || !serviceTypeReflect.AssignableTo(decoratorType.In(0)) {
		return fmt.Errorf("decorator must accept a parameter of type %v", serviceTypeReflect)
	}

	if decoratorType.NumOut() != 1 || !decoratorType.Out(0).AssignableTo(serviceTypeReflect) {
		return fmt.Errorf("decorator must return a value of type %v", serviceTypeReflect)
	}

	if _, exists := c.decorators[serviceTypeReflect]; !exists {
		c.decorators[serviceTypeReflect] = make([]interface{}, 0)
	}
	c.decorators[serviceTypeReflect] = append(c.decorators[serviceTypeReflect], decorator)

	return nil
}

// AddDecoratorByName adds a decorator to a service by name
func (c *DIContainer) AddDecoratorByName(name string, decorator interface{}) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	descriptor, exists := c.servicesByName[name]
	if !exists {
		return &ServiceNotFoundError{ServiceName: name}
	}

	// Validate decorator is a function
	decoratorType := reflect.TypeOf(decorator)
	if decoratorType.Kind() != reflect.Func {
		return fmt.Errorf("decorator must be a function, got %v", decoratorType)
	}

	// Check if decorator accepts and returns the service type
	if decoratorType.NumIn() != 1 || !descriptor.ServiceType.AssignableTo(decoratorType.In(0)) {
		return fmt.Errorf("decorator must accept a parameter of type %v", descriptor.ServiceType)
	}

	if decoratorType.NumOut() != 1 || !decoratorType.Out(0).AssignableTo(descriptor.ServiceType) {
		return fmt.Errorf("decorator must return a value of type %v", descriptor.ServiceType)
	}

	if _, exists := c.decoratorsByName[name]; !exists {
		c.decoratorsByName[name] = make([]interface{}, 0)
	}
	c.decoratorsByName[name] = append(c.decoratorsByName[name], decorator)

	return nil
}

// OnActivation adds an activation callback to a service
func (c *DIContainer) OnActivation(serviceType interface{}, callback ActivationFunc) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		return &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	// Add callback to all descriptors of this type
	for _, descriptor := range descriptors {
		descriptor.OnActivate = append(descriptor.OnActivate, callback)
	}

	return nil
}

// OnDeactivation adds a deactivation callback to a service
func (c *DIContainer) OnDeactivation(serviceType interface{}, callback DeactivationFunc) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		return &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	// Add callback to all descriptors of this type
	for _, descriptor := range descriptors {
		descriptor.OnDeactivate = append(descriptor.OnDeactivate, callback)
	}

	return nil
}

// Configure configures the container
func (c *DIContainer) Configure(config ContainerConfig) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.config = config
	return nil
}

// HasService checks if a service is registered
func (c *DIContainer) HasService(serviceType interface{}) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	descriptors, exists := c.services[serviceTypeReflect]
	return exists && len(descriptors) > 0
}

// HasServiceWithName checks if a service with a given name is registered
func (c *DIContainer) HasServiceWithName(name string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	_, exists := c.servicesByName[name]
	return exists
}

// GetRegisteredServices returns all registered services
func (c *DIContainer) GetRegisteredServices() []*ServiceDescriptor {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	services := make([]*ServiceDescriptor, 0)
	for _, descriptors := range c.services {
		services = append(services, descriptors...)
	}

	return services
}

func (c *DIContainer) createInstance(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	switch descriptor.Lifecycle {
	case Singleton:
		return c.createSingleton(ctx, descriptor)
	case Transient:
		return c.createTransient(ctx, descriptor)
	case Factory:
		return c.createFactory(descriptor)
	case Lazy:
		return c.createLazy(ctx, descriptor)
	case Scoped:
		return c.createTransient(ctx, descriptor) // Scoped services are handled by the scope
	default:
		return c.createTransient(ctx, descriptor)
	}
}

func (c *DIContainer) createLazy(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	// First check if instance already exists without acquiring the write lock
	descriptor.mutex.RLock()
	instance := descriptor.Instance
	descriptor.mutex.RUnlock()

	if instance != nil {
		if c.config.EnableMetrics {
			descriptor.mutex.Lock()
			descriptor.AccessCount++
			descriptor.mutex.Unlock()
		}

		// Run activation callbacks
		for _, callback := range descriptor.OnActivate {
			if err := callback(instance); err != nil {
				return nil, err
			}
		}

		return instance, nil
	}

	// Instance doesn't exist, acquire write lock to create it
	descriptor.mutex.Lock()

	// Double-check if instance was created while we were waiting for the lock
	if descriptor.Instance != nil {
		instance = descriptor.Instance
		descriptor.mutex.Unlock()

		if c.config.EnableMetrics {
			descriptor.mutex.Lock()
			descriptor.AccessCount++
			descriptor.mutex.Unlock()
		}

		// Run activation callbacks
		for _, callback := range descriptor.OnActivate {
			if err := callback(instance); err != nil {
				return nil, err
			}
		}

		return instance, nil
	}

	var err error
	if descriptor.ConstructorFunc != nil {
		instance, err = c.createFromConstructor(ctx, descriptor)
	} else {
		instance, err = c.createTransient(ctx, descriptor)
	}

	if err != nil {
		descriptor.mutex.Unlock()
		return nil, err
	}

	descriptor.Instance = instance

	if c.config.EnableMetrics {
		descriptor.AccessCount++
	}

	descriptor.mutex.Unlock()

	// Run activation callbacks
	for _, callback := range descriptor.OnActivate {
		if err := callback(instance); err != nil {
			return nil, err
		}
	}

	return instance, nil
}

func (c *DIContainer) createFactory(descriptor *ServiceDescriptor) (interface{}, error) {
	if descriptor.Factory == nil {
		return nil, fmt.Errorf("factory function not provided for service %v", descriptor.ServiceType)
	}

	instance, err := descriptor.Factory(c)
	if err != nil {
		return nil, err
	}

	// Run activation callbacks
	for _, callback := range descriptor.OnActivate {
		if err := callback(instance); err != nil {
			return nil, err
		}
	}

	if c.config.EnableMetrics {
		descriptor.mutex.Lock()
		descriptor.AccessCount++
		descriptor.mutex.Unlock()
	}

	return instance, nil
}

func (c *DIContainer) createSingleton(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	// First check if instance already exists without acquiring the write lock
	descriptor.mutex.RLock()
	instance := descriptor.Instance
	descriptor.mutex.RUnlock()

	if instance != nil {
		if c.config.EnableMetrics {
			descriptor.mutex.Lock()
			descriptor.AccessCount++
			descriptor.mutex.Unlock()
		}

		// Run activation callbacks
		for _, callback := range descriptor.OnActivate {
			if err := callback(instance); err != nil {
				return nil, err
			}
		}

		return instance, nil
	}

	// Instance doesn't exist, acquire write lock to create it
	descriptor.mutex.Lock()

	// Double-check if instance was created while we were waiting for the lock
	if descriptor.Instance != nil {
		instance = descriptor.Instance
		descriptor.mutex.Unlock()

		if c.config.EnableMetrics {
			descriptor.mutex.Lock()
			descriptor.AccessCount++
			descriptor.mutex.Unlock()
		}

		// Run activation callbacks
		for _, callback := range descriptor.OnActivate {
			if err := callback(instance); err != nil {
				return nil, err
			}
		}

		return instance, nil
	}

	// Create the instance
	var err error
	if descriptor.ConstructorFunc != nil {
		instance, err = c.createFromConstructor(ctx, descriptor)
	} else if descriptor.Factory != nil {
		instance, err = descriptor.Factory(c)
	} else {
		instance, err = c.createTransient(ctx, descriptor)
	}

	if err != nil {
		descriptor.mutex.Unlock()
		return nil, err
	}

	descriptor.Instance = instance

	if c.config.EnableMetrics {
		descriptor.AccessCount++
	}

	descriptor.mutex.Unlock()

	// Run activation callbacks
	for _, callback := range descriptor.OnActivate {
		if err := callback(instance); err != nil {
			return nil, err
		}
	}

	return instance, nil
}

func (c *DIContainer) createFromConstructor(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	if descriptor.ConstructorFunc == nil {
		return nil, fmt.Errorf("constructor function not provided for service %v", descriptor.ServiceType)
	}

	constructorValue := reflect.ValueOf(descriptor.ConstructorFunc)
	constructorType := constructorValue.Type()

	// Prepare arguments for constructor
	args := make([]reflect.Value, constructorType.NumIn())
	for i := 0; i < constructorType.NumIn(); i++ {
		paramType := constructorType.In(i)

		// Check if parameter is context.Context
		if paramType.Implements(reflect.TypeOf((*context.Context)(nil)).Elem()) {
			args[i] = reflect.ValueOf(ctx)
			continue
		}

		// Resolve parameter from container
		param, err := c.ResolveWithContext(ctx, paramType)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve parameter %d of type %v for constructor: %w", i, paramType, err)
		}
		args[i] = reflect.ValueOf(param)
	}

	// Call constructor
	results := constructorValue.Call(args)

	// Check for error
	if len(results) > 1 && !results[len(results)-1].IsNil() {
		err := results[len(results)-1].Interface().(error)
		return nil, fmt.Errorf("constructor returned error: %w", err)
	}

	// Return instance
	return results[0].Interface(), nil
}

func (c *DIContainer) createTransient(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	if descriptor.ConstructorFunc != nil {
		return c.createFromConstructor(ctx, descriptor)
	}

	if descriptor.Factory != nil {
		return descriptor.Factory(c)
	}

	if descriptor.Implementation == nil {
		return nil, fmt.Errorf("implementation not provided for service %v", descriptor.ServiceType)
	}

	implType := reflect.TypeOf(descriptor.Implementation)
	if implType.Kind() == reflect.Ptr {
		implType = implType.Elem()
	}
	// Create new instance
	instance := reflect.New(implType)

	// Inject dependencies
	if err := c.injectDependencies(ctx, instance, descriptor.ServiceType); err != nil {
		return nil, err
	}

	// Run activation callbacks
	result := instance.Interface()
	for _, callback := range descriptor.OnActivate {
		if err := callback(result); err != nil {
			return nil, err
		}
	}

	if c.config.EnableMetrics {
		descriptor.mutex.Lock()
		descriptor.AccessCount++
		descriptor.mutex.Unlock()
	}

	return result, nil
}

// injectDependencies injects dependencies into an instance
// Modified to properly track the resolution stack for circular dependency detection
func (c *DIContainer) injectDependencies(ctx context.Context, instance reflect.Value, serviceType reflect.Type) error {
	// Create initial resolution context if not present
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	if instance.Kind() == reflect.Ptr {
		instance = instance.Elem()
	}

	// Skip if not a struct
	if instance.Kind() != reflect.Struct {
		return nil
	}

	instanceType := instance.Type()

	// Field injection
	for i := 0; i < instanceType.NumField(); i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		field := instanceType.Field(i)

		// Check for inject tag
		if field.Tag.Get("inject") == "true" || field.Tag.Get("di") == "true" {
			fieldValue := instance.Field(i)

			// Skip if field is not settable
			if !fieldValue.CanSet() {
				continue
			}

			fieldType := field.Type

			// Try to resolve by name first if provided
			var dependency interface{}
			var err error

			injectName := field.Tag.Get("name")

			if injectName != "" {
				dependency, err = c.ResolveByNameWithContext(ctx, injectName)
			} else {
				dependency, err = c.ResolveWithContext(ctx, fieldType)
			}

			if dependency == nil && err != nil {
				dependency, err = c.ResolveByNameWithContext(ctx, c.DefaultName(fieldType))

				if err != nil || dependency == nil {
					// If auto-wiring is disabled, return error
					if !c.config.EnableAutoWiring {
						return err
					}
					// If auto-wiring is enabled, skip this field
					continue
				}
			}

			if err != nil {
				// Check if it's a circular dependency error
				if _, ok := err.(*CircularDependencyError); ok {
					return err // Propagate circular dependency errors
				}

				// If auto-wiring is disabled, return error
				if !c.config.EnableAutoWiring {
					return err
				}
				// If auto-wiring is enabled, skip this field
				continue
			}

			fieldValue.Set(reflect.ValueOf(dependency))
		}
	}

	// Method injection for methods with "PostConstruct" tag
	for i := 0; i < instance.NumMethod(); i++ {
		method := instanceType.Method(i)
		methodValue := instance.Method(i)

		if method.Name == "PostConstruct" {
			methodType := methodValue.Type()

			// Prepare arguments
			args := make([]reflect.Value, methodType.NumIn())
			for j := 0; j < methodType.NumIn(); j++ {
				paramType := methodType.In(j)

				// Check if parameter is context.Context
				if paramType.Implements(reflect.TypeOf((*context.Context)(nil)).Elem()) {
					args[j] = reflect.ValueOf(ctx)
					continue
				}

				// Resolve parameter from container
				param, err := c.ResolveWithContext(ctx, paramType)
				if err != nil {
					return err
				}
				args[j] = reflect.ValueOf(param)
			}

			// Call method
			methodValue.Call(args)
		}
	}

	return nil
}

// CreateScope creates a new scope
func (c *DIContainer) CreateScope() Scope {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	scopeID := fmt.Sprintf("scope-%d", len(c.scopes))
	scope := &ScopeImpl{
		parent:    c,
		instances: make(map[string]interface{}),
		id:        scopeID,
	}
	c.scopes[scopeID] = scope

	// Emit scope created event
	if c.config.EnableEventSystem {
		c.emitEvent(Event{
			Type:      "ScopeCreated",
			ServiceID: scopeID,
			Data:      scope,
			Timestamp: time.Now(),
		})
	}

	return scope
}

// Dispose disposes of the container and all its scopes
func (c *DIContainer) Dispose() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Dispose all scopes
	for _, scope := range c.scopes {
		scope.Dispose()
	}
	c.scopes = make(map[string]Scope)

	// Dispose all singleton instances
	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			if descriptor.Instance != nil {
				// Run deactivation callbacks
				for _, callback := range descriptor.OnDeactivate {
					_ = callback(descriptor.Instance)
				}

				// Call Dispose method if available
				if disposable, ok := descriptor.Instance.(interface{ Dispose() }); ok {
					disposable.Dispose()
				}

				descriptor.Instance = nil
			}
		}
	}

	// Emit disposed event
	if c.config.EnableEventSystem {
		c.emitEvent(Event{
			Type:      "ContainerDisposed",
			ServiceID: "",
			Data:      nil,
			Timestamp: time.Now(),
		})
	}
}

// PrettyPrint prints the container's services
func (c *DIContainer) PrettyPrint() {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Build data rows
	var data [][]string
	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			var instanceInfo string
			var addressInfo string
			var valueInfo string
			var dependenciesInfo string

			if descriptor.Instance != nil {
				info := c.getInstanceInfo(descriptor.Instance)

				addressInfo = info.Address
				valueInfo = fmt.Sprintf("%T", info.Value)

				dependencies := make([]string, 0)
				for _, dependency := range info.Dependencies {
					dependencies = append(dependencies, dependency.Address)
				}

				if len(dependencies) > 0 {
					dependenciesInfo = strings.Join(dependencies, ", ")
				} else {
					dependenciesInfo = "None"
				}

				instanceInfo = fmt.Sprintf("%T", descriptor.Instance)
			} else {
				if descriptor.Implementation != nil {
					instanceInfo = fmt.Sprintf("%T", descriptor.Implementation)
				} else if descriptor.ConstructorFunc != nil {
					instanceInfo = fmt.Sprintf("Constructor: %s", runtime.FuncForPC(reflect.ValueOf(descriptor.ConstructorFunc).Pointer()).Name())
				} else if descriptor.Factory != nil {
					instanceInfo = fmt.Sprintf("Factory: %s", runtime.FuncForPC(reflect.ValueOf(descriptor.Factory).Pointer()).Name())
				} else {
					instanceInfo = "Unknown"
				}

				addressInfo = "Not instantiated"
				valueInfo = "Not instantiated"
				dependenciesInfo = "Unknown"
			}

			lifecycle, ok := readableLifeCycles[descriptor.Lifecycle]
			if !ok {
				lifecycle = "Unknown"
			}

			name := descriptor.ServiceName
			if name == "" {
				name = "Unnamed"
			}

			tags := strings.Join(descriptor.Tags, ", ")
			if tags == "" {
				tags = "None"
			}

			data = append(data, []string{
				descriptor.ServiceType.String(),
				name,
				instanceInfo,
				lifecycle,
				addressInfo,
				valueInfo,
				dependenciesInfo,
				tags,
				fmt.Sprintf("%d", descriptor.AccessCount),
			})
		}
	}

	// Configure colors
	colorCfg := renderer.ColorizedConfig{
		Header: renderer.Tint{
			FG: renderer.Colors{color.FgGreen, color.Bold},
		},
		Column: renderer.Tint{
			FG: renderer.Colors{color.FgHiCyan},
			Columns: []renderer.Tint{
				{FG: renderer.Colors{color.FgMagenta}},   // Type
				{FG: renderer.Colors{color.FgYellow}},    // Name
				{},                                       // Instance
				{FG: renderer.Colors{color.FgHiBlue}},    // Life Cycle
				{},                                       // Address
				{FG: renderer.Colors{color.FgHiMagenta}}, // Value
				{FG: renderer.Colors{color.FgHiYellow}},  // Dependencies
				{FG: renderer.Colors{color.FgHiGreen}},   // Tags
				{FG: renderer.Colors{color.FgHiWhite}},   // Access Count
			},
		},
		Border:    renderer.Tint{FG: renderer.Colors{color.FgWhite}},
		Separator: renderer.Tint{FG: renderer.Colors{color.FgWhite}},
	}

	// Build and configure the table
	table := tablewriter.NewTable(os.Stdout,
		tablewriter.WithRenderer(renderer.NewColorized(colorCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
				Alignment:    tw.CellAlignment{Global: tw.AlignLeft},
				ColMaxWidths: tw.CellWidth{Global: 30},
			},
		}),
	)

	table.Header([]string{"Service Type", "Name", "Instance", "Life Cycle", "Address", "Value", "Dependencies", "Tags", "Access Count"})
	table.Bulk(data)

	fmt.Println(color.New(color.Bold).Sprint(" Dependency Injection Container"))
	table.Render()

	// Print scopes
	if len(c.scopes) > 0 {
		fmt.Println(color.New(color.Bold).Sprint("\\ud83d Scopes"))
		for id, _ := range c.scopes {
			fmt.Printf("- %s\n", id)
		}
	}
}

// GetInstanceInfo returns instance information
func (c *DIContainer) GetInstanceInfo(serviceType interface{}) (InstanceInfo, error) {
	instance, err := c.Resolve(serviceType)

	if err != nil {
		return InstanceInfo{}, err
	}

	info := *c.getInstanceInfo(instance)

	desc, exists := c.getDescriptorsByServices(serviceType)

	if exists {
		info.AccessCount = desc.AccessCount
	}

	return info, nil
}

// getInstanceInfo returns instance information
func (c *DIContainer) getDescriptorsByServices(serviceType interface{}) (*ServiceDescriptor, bool) {
	c.mutex.RLock()
	descriptor, exists := c.servicesByName[c.DefaultName(serviceType)]
	c.mutex.RUnlock()

	return descriptor, exists
}

// getInstanceInfo returns instance information
func (c *DIContainer) getInstanceInfo(instance interface{}) *InstanceInfo {
	info := &InstanceInfo{
		Address:     fmt.Sprintf("%p", instance),
		Type:        reflect.TypeOf(instance),
		Value:       instance,
		CreatedAt:   time.Now(),
		AccessCount: 0,
		Metadata:    make(map[string]interface{}),
	}
	info.Dependencies = c.getDependencies(instance)
	return info
}

// getDependencies returns dependencies of an instance
func (c *DIContainer) getDependencies(instance interface{}) []InstanceInfo {
	dependencies := make([]InstanceInfo, 0)
	if instance == nil {
		return dependencies
	}

	instanceValue := reflect.ValueOf(instance)
	if instanceValue.Kind() == reflect.Ptr {
		instanceValue = instanceValue.Elem()
	}

	// Skip if not a struct
	if instanceValue.Kind() != reflect.Struct {
		return dependencies
	}

	instanceType := instanceValue.Type()

	for i := 0; i < instanceType.NumField(); i++ {
		field := instanceType.Field(i)
		if field.Tag.Get("inject") == "true" || field.Tag.Get("di") == "true" {
			fieldValue := instanceValue.Field(i)

			// Skip if field is zero value
			if fieldValue.IsZero() {
				continue
			}

			dependency := fieldValue.Interface()
			dependencies = append(dependencies, *c.getInstanceInfo(dependency))
		}
	}

	return dependencies
}

// getServiceID returns a unique identifier for a service descriptor
func getServiceID(descriptor *ServiceDescriptor) string {
	if descriptor.ServiceName != "" {
		return descriptor.ServiceName
	}
	return descriptor.ServiceType.String()
}

// emitEvent emits an event
func (c *DIContainer) emitEvent(event Event) {
	if !c.config.EnableEventSystem {
		return
	}

	//c.mutex.RLock()
	listeners, ok := c.eventListeners[event.Type]
	//c.mutex.RUnlock()

	if ok {
		for _, listener := range listeners {
			go listener(event)
		}
	}

	// Also notify "all" listeners
	//c.mutex.RLock()
	listeners, ok = c.eventListeners["*"]
	//c.mutex.RUnlock()

	if ok {
		for _, listener := range listeners {
			go listener(event)
		}
	}
}

// ScopeImpl represents a scope implementation
type ScopeImpl struct {
	parent    *DIContainer
	instances map[string]interface{}
	id        string
	mutex     sync.RWMutex
}

func (s *ScopeImpl) GetParent() Container {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.parent
}

func (s *ScopeImpl) GetInstances() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.instances
}

func (s *ScopeImpl) GetId() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.id
}

// Resolve resolves a service within the scope
func (s *ScopeImpl) Resolve(serviceType interface{}) (interface{}, error) {
	return s.ResolveWithContext(context.Background(), serviceType)
}

// ResolveWithContext resolves a service within the scope with context
func (s *ScopeImpl) ResolveWithContext(ctx context.Context, serviceType interface{}) (interface{}, error) {
	// Create initial resolution context if not present
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	serviceKey := serviceTypeReflect.String()

	s.mutex.RLock()
	instance, exists := s.instances[serviceKey]
	s.mutex.RUnlock()

	if exists {
		return instance, nil
	}

	s.parent.mutex.RLock()
	descriptors, exists := s.parent.services[serviceTypeReflect]
	s.parent.mutex.RUnlock()

	if !exists || len(descriptors) == 0 {
		return nil, &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	// Find descriptor with matching lifecycle
	var descriptor *ServiceDescriptor
	for _, d := range descriptors {
		if d.Lifecycle == Scoped {
			descriptor = d
			break
		}
	}

	// If no scoped service found, use the first one
	if descriptor == nil {
		descriptor = descriptors[0]
	}

	// For non-scoped services, delegate to parent
	if descriptor.Lifecycle != Scoped {
		return s.parent.ResolveWithContext(ctx, serviceType)
	}

	// Check for circular dependencies
	newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	// Create instance for scoped service
	instance, err = s.parent.createTransient(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	// Store instance in scope
	s.mutex.Lock()
	s.instances[serviceKey] = instance
	s.mutex.Unlock()

	return instance, nil
}

// ResolveByName resolves a service by name within the scope
func (s *ScopeImpl) ResolveByName(name string) (interface{}, error) {
	return s.ResolveByNameWithContext(context.Background(), name)
}

// ResolveByNameWithContext resolves a service by name within the scope with context
func (s *ScopeImpl) ResolveByNameWithContext(ctx context.Context, name string) (interface{}, error) {
	// Create initial resolution context if not present
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	serviceKey := "name:" + name

	s.mutex.RLock()
	instance, exists := s.instances[serviceKey]
	s.mutex.RUnlock()

	if exists {
		return instance, nil
	}

	s.parent.mutex.RLock()
	descriptor, exists := s.parent.servicesByName[name]
	s.parent.mutex.RUnlock()

	if !exists {
		return nil, &ServiceNotFoundError{ServiceName: name}
	}

	// For non-scoped services, delegate to parent
	if descriptor.Lifecycle != Scoped {
		return s.parent.ResolveByNameWithContext(ctx, name)
	}

	// Check for circular dependencies
	newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	// Create instance for scoped service
	instance, err = s.parent.createTransient(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	// Store instance in scope
	s.mutex.Lock()
	s.instances[serviceKey] = instance
	s.mutex.Unlock()

	return instance, nil
}

// ResolveAll resolves all services of a given type within the scope
func (s *ScopeImpl) ResolveAll(serviceType interface{}) ([]interface{}, error) {
	ctx := context.Background()
	ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})

	var serviceTypeReflect reflect.Type
	if st, ok := serviceType.(reflect.Type); ok {
		serviceTypeReflect = st
	} else {
		serviceTypeReflect = reflect.TypeOf(serviceType)

		// If it's a pointer to an interface, get the element type
		if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
			serviceTypeReflect = serviceTypeReflect.Elem()
		}
	}

	s.parent.mutex.RLock()
	descriptors, exists := s.parent.services[serviceTypeReflect]
	s.parent.mutex.RUnlock()

	if !exists || len(descriptors) == 0 {
		return []interface{}{}, nil
	}

	instances := make([]interface{}, 0, len(descriptors))
	for _, descriptor := range descriptors {
		var instance interface{}

		if descriptor.Lifecycle == Scoped {
			// For scoped services, check if already instantiated
			serviceKey := descriptor.ServiceType.String()
			if descriptor.ServiceName != "" {
				serviceKey = "name:" + descriptor.ServiceName
			}

			s.mutex.RLock()
			instance, exists = s.instances[serviceKey]
			s.mutex.RUnlock()

			if !exists {
				// Check for circular dependencies
				newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
				if err != nil {
					return nil, err
				}

				// Create new instance
				instance, err = s.parent.createTransient(newCtx, descriptor)
				if err != nil {
					return nil, err
				}

				// Store instance in scope
				s.mutex.Lock()
				s.instances[serviceKey] = instance
				s.mutex.Unlock()
			}
		} else {
			// For non-scoped services, delegate to parent
			// Check for circular dependencies
			newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
			if err != nil {
				return nil, err
			}

			instance, err = s.parent.createInstance(newCtx, descriptor)
			if err != nil {
				return nil, err
			}
		}

		instances = append(instances, instance)
	}

	return instances, nil
}

// Dispose disposes of the scope
func (s *ScopeImpl) Dispose() {
	s.mutex.Lock()

	// Create a copy of instances to avoid holding the lock during disposal
	instances := make(map[string]interface{})
	for k, v := range s.instances {
		instances[k] = v
	}

	// Clear the instances map
	s.instances = make(map[string]interface{})

	s.mutex.Unlock()

	// Dispose of all scoped instances
	for _, instance := range instances {
		// Run deactivation callbacks if available
		if descriptor, ok := s.parent.getDescriptorForInstance(instance); ok {
			for _, callback := range descriptor.OnDeactivate {
				_ = callback(instance)
			}
		}

		// Call Dispose method if available
		if disposable, ok := instance.(interface{ Dispose() }); ok {
			disposable.Dispose()
		}
	}

	// Remove from parent's scopes
	s.parent.mutex.Lock()
	delete(s.parent.scopes, s.id)
	s.parent.mutex.Unlock()

	// Emit scope disposed event
	if s.parent.config.EnableEventSystem {
		s.parent.emitEvent(Event{
			Type:      "ScopeDisposed",
			ServiceID: s.id,
			Data:      nil,
			Timestamp: time.Now(),
		})
	}
}

// getDescriptorForInstance returns the descriptor for an instance
func (c *DIContainer) getDescriptorForInstance(instance interface{}) (*ServiceDescriptor, bool) {
	instanceType := reflect.TypeOf(instance)

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Check by type
	if descriptors, ok := c.services[instanceType]; ok && len(descriptors) > 0 {
		return descriptors[0], true
	}

	// Check all descriptors
	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			if descriptor.Instance == instance {
				return descriptor, true
			}
		}
	}

	return nil, false
}

// PrettyPrint prints the scope's services
func (s *ScopeImpl) PrettyPrint() {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Configure colors
	colorCfg := renderer.ColorizedConfig{
		Header: renderer.Tint{
			FG: renderer.Colors{color.FgGreen, color.Bold},
		},
		Column: renderer.Tint{
			FG: renderer.Colors{color.FgHiCyan},
			Columns: []renderer.Tint{
				{FG: renderer.Colors{color.FgMagenta}},   // Type
				{FG: renderer.Colors{color.FgYellow}},    // Name
				{},                                       // Instance
				{FG: renderer.Colors{color.FgHiBlue}},    // Life Cycle
				{},                                       // Address
				{FG: renderer.Colors{color.FgHiMagenta}}, // Value
				{FG: renderer.Colors{color.FgHiYellow}},  // Dependencies
			},
		},
		Border:    renderer.Tint{FG: renderer.Colors{color.FgWhite}},
		Separator: renderer.Tint{FG: renderer.Colors{color.FgWhite}},
	}

	// Build and configure the table
	table := tablewriter.NewTable(os.Stdout,
		tablewriter.WithRenderer(renderer.NewColorized(colorCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
				Alignment:    tw.CellAlignment{Global: tw.AlignLeft},
				ColMaxWidths: tw.CellWidth{Global: 30},
			},
		}),
	)

	table.Header([]string{"Service Type", "Name", "Instance", "Life Cycle", "Address", "Value", "Dependencies"})

	var data [][]string
	for key, instance := range s.instances {
		info := s.parent.getInstanceInfo(instance)

		var name string
		var lifecycle string

		if strings.HasPrefix(key, "name:") {
			name = strings.TrimPrefix(key, "name:")

			s.parent.mutex.RLock()
			descriptor, exists := s.parent.servicesByName[name]
			s.parent.mutex.RUnlock()

			if exists {
				if lc, ok := readableLifeCycles[descriptor.Lifecycle]; ok {
					lifecycle = lc
				} else {
					lifecycle = "Unknown"
				}
			} else {
				lifecycle = "Unknown"
			}
		} else {
			name = "Unnamed"

			s.parent.mutex.RLock()
			descriptors, exists := s.parent.services[info.Type]
			s.parent.mutex.RUnlock()

			if exists && len(descriptors) > 0 {
				if lc, ok := readableLifeCycles[descriptors[0].Lifecycle]; ok {
					lifecycle = lc
				} else {
					lifecycle = "Unknown"
				}
			} else {
				lifecycle = "Unknown"
			}
		}

		dependencies := make([]string, 0)
		for _, dependency := range info.Dependencies {
			dependencies = append(dependencies, dependency.Address)
		}

		dependenciesInfo := "None"
		if len(dependencies) > 0 {
			dependenciesInfo = strings.Join(dependencies, ", ")
		}

		data = append(data, []string{
			info.Type.String(),
			name,
			fmt.Sprintf("%T", info.Value),
			lifecycle,
			info.Address,
			fmt.Sprintf("%v", info.Value),
			dependenciesInfo,
		})
	}

	table.Bulk(data)

	fmt.Println(color.New(color.Bold).Sprintf(" Scope %s", s.id))
	table.Render()
}

// GetInstanceInfo returns instance information in the scope
func (s *ScopeImpl) GetInstanceInfo(serviceType interface{}) (InstanceInfo, error) {
	instance, err := s.Resolve(serviceType)
	if err != nil {
		return InstanceInfo{}, err
	}
	return *s.parent.getInstanceInfo(instance), nil
}
