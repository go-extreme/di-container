package container

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"
)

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

	serviceTypeReflect := c.getServiceType(serviceType)
	
	if err := c.validateRegistration(serviceTypeReflect, implementation, factory, constructor); err != nil {
		c.mutex.Unlock()
		return err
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
	defer cancel()

	if err := c.injectDependencies(ctx, reflect.ValueOf(descriptor.Instance)); err != nil {
		return err
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, exists := c.services[serviceTypeReflect]; !exists {
		c.services[serviceTypeReflect] = make([]*ServiceDescriptor, 0)
	}
	c.services[serviceTypeReflect] = append(c.services[serviceTypeReflect], descriptor)

	if name != "" {
		if c.config.EnableServiceReplacement || !c.HasServiceWithName(name) {
			c.servicesByName[name] = descriptor
		} else {
			return &ServiceAlreadyRegisteredError{ServiceName: name}
		}
	}

	if c.config.EnableEventSystem {
		c.emitEvent(Event{Type: EventServiceRegistered, ServiceID: name, Data: descriptor, Timestamp: time.Now()})
	}

	return nil
}

func (c *DIContainer) getServiceType(serviceType interface{}) reflect.Type {
	if st, ok := serviceType.(reflect.Type); ok {
		return st
	}
	serviceTypeReflect := reflect.TypeOf(serviceType)
	if serviceTypeReflect.Kind() == reflect.Ptr && serviceTypeReflect.Elem().Kind() == reflect.Interface {
		return serviceTypeReflect.Elem()
	}
	return serviceTypeReflect
}

func (c *DIContainer) validateRegistration(serviceTypeReflect reflect.Type, implementation interface{}, factory FactoryFunc, constructor interface{}) error {
	if factory == nil && constructor == nil && implementation != nil {
		implType := reflect.TypeOf(implementation)
		if implType.Kind() == reflect.Ptr && implType.Elem().Kind() == reflect.Interface {
			implType = implType.Elem()
		}

		if !implType.AssignableTo(serviceTypeReflect) && serviceTypeReflect.Kind() == reflect.Interface {
			if !(implType.Implements(serviceTypeReflect) || (implType.Kind() == reflect.Ptr && implType.Elem().Implements(serviceTypeReflect))) {
				// Allow comparable types and pointers
				if !implType.Comparable() && implType.Kind() != reflect.Ptr {
					return &ImplementationTypeMismatchError{ImplementationType: implType, ServiceType: serviceTypeReflect}
				}
			}
		}
	}

	if constructor != nil {
		return c.validateConstructor(constructor, serviceTypeReflect)
	}

	return nil
}

func (c *DIContainer) validateConstructor(constructor interface{}, serviceTypeReflect reflect.Type) error {
	constructorType := reflect.TypeOf(constructor)
	if constructorType.Kind() != reflect.Func {
		return &InvalidConstructorError{ConstructorType: constructorType, Reason: ErrMsgMustBeFunction}
	}
	if constructorType.NumOut() < 1 {
		return &InvalidConstructorError{ConstructorType: constructorType, Reason: ErrMsgMustReturnAtLeastOneValue}
	}
	if !constructorType.Out(0).AssignableTo(serviceTypeReflect) {
		return &InvalidConstructorError{ConstructorType: constructorType, Reason: fmt.Sprintf("first return value must be assignable to service type %v", serviceTypeReflect)}
	}
	if constructorType.NumOut() > 1 && !constructorType.Out(constructorType.NumOut()-1).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		return &InvalidConstructorError{ConstructorType: constructorType, Reason: ErrMsgLastReturnMustBeError}
	}
	return nil
}
