package di_container

import "context"

var Instance Container

// Container represents a v2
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
	DefaultName(serviceName interface{}) string

	// Constructor registration methods
	RegisterConstructor(serviceType interface{}, constructor interface{}) error
	RegisterConstructorWithName(name string, serviceType interface{}, constructor interface{}) error

	// Inject dependencies into existing instance
	Inject(instance interface{}) error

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
