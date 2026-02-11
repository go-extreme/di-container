package container

import (
	"context"
	"fmt"
	"reflect"
	"time"
)

// AddTag adds a tag to a service
func (c *DIContainer) AddTag(serviceType interface{}, tag string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	serviceTypeReflect := c.getServiceType(serviceType)
	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		return &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	for _, descriptor := range descriptors {
		if !contains(descriptor.Tags, tag) {
			descriptor.Tags = append(descriptor.Tags, tag)
		}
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

	if !contains(descriptor.Tags, tag) {
		descriptor.Tags = append(descriptor.Tags, tag)
	}
	return nil
}

// GetByTag returns all services with a given tag
func (c *DIContainer) GetByTag(tag string) ([]interface{}, error) {
	ctx := withResolutionContext(context.Background(), &resolutionContext{stack: make([]string, 0)})

	c.mutex.RLock()
	var taggedDescriptors []*ServiceDescriptor
	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			if contains(descriptor.Tags, tag) {
				taggedDescriptors = append(taggedDescriptors, descriptor)
			}
		}
	}
	c.mutex.RUnlock()

	services := make([]interface{}, 0, len(taggedDescriptors))
	for _, descriptor := range taggedDescriptors {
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

	serviceTypeReflect := c.getServiceType(serviceType)

	if err := c.validateDecorator(decorator, serviceTypeReflect); err != nil {
		return err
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

	if err := c.validateDecorator(decorator, descriptor.ServiceType); err != nil {
		return err
	}

	if _, exists := c.decoratorsByName[name]; !exists {
		c.decoratorsByName[name] = make([]interface{}, 0)
	}
	c.decoratorsByName[name] = append(c.decoratorsByName[name], decorator)

	return nil
}

func (c *DIContainer) validateDecorator(decorator interface{}, serviceType reflect.Type) error {
	decoratorType := reflect.TypeOf(decorator)
	if decoratorType.Kind() != reflect.Func {
		return &InvalidDecoratorError{DecoratorType: decoratorType, ServiceType: serviceType, Reason: ErrMsgMustBeFunction}
	}
	if decoratorType.NumIn() != 1 || !serviceType.AssignableTo(decoratorType.In(0)) {
		return &InvalidDecoratorError{DecoratorType: decoratorType, ServiceType: serviceType, Reason: fmt.Sprintf("must accept a parameter of type %v", serviceType)}
	}
	if decoratorType.NumOut() != 1 || !decoratorType.Out(0).AssignableTo(serviceType) {
		return &InvalidDecoratorError{DecoratorType: decoratorType, ServiceType: serviceType, Reason: fmt.Sprintf("must return a value of type %v", serviceType)}
	}
	return nil
}

// OnActivation adds an activation callback to a service
func (c *DIContainer) OnActivation(serviceType interface{}, callback ActivationFunc) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	serviceTypeReflect := c.getServiceType(serviceType)
	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		return &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	for _, descriptor := range descriptors {
		descriptor.OnActivate = append(descriptor.OnActivate, callback)
	}
	return nil
}

// OnDeactivation adds a deactivation callback to a service
func (c *DIContainer) OnDeactivation(serviceType interface{}, callback DeactivationFunc) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	serviceTypeReflect := c.getServiceType(serviceType)
	descriptors, exists := c.services[serviceTypeReflect]
	if !exists || len(descriptors) == 0 {
		return &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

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

	serviceTypeReflect := c.getServiceType(serviceType)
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

// GetScopes returns all scopes
func (c *DIContainer) GetScopes() map[string]Scope {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.scopes
}

// CreateScope creates a new scope
func (c *DIContainer) CreateScope() Scope {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	scopeID := fmt.Sprintf("%s%d", KeyPrefixScope, len(c.scopes))
	scope := &ScopeImpl{
		parent:    c,
		instances: make(map[string]interface{}),
		id:        scopeID,
	}
	c.scopes[scopeID] = scope

	if c.config.EnableEventSystem {
		c.emitEvent(Event{Type: EventScopeCreated, ServiceID: scopeID, Data: scope, Timestamp: time.Now()})
	}

	return scope
}

// Dispose disposes of the container and all its scopes
func (c *DIContainer) Dispose() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, scope := range c.scopes {
		scope.Dispose()
	}
	c.scopes = make(map[string]Scope)

	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			if descriptor.Instance != nil {
				for _, callback := range descriptor.OnDeactivate {
					_ = callback(descriptor.Instance)
				}

				if disposable, ok := descriptor.Instance.(interface{ Dispose() }); ok {
					disposable.Dispose()
				}

				descriptor.Instance = nil
			}
		}
	}

	if c.config.EnableEventSystem {
		c.emitEvent(Event{Type: EventContainerDisposed, ServiceID: "", Data: nil, Timestamp: time.Now()})
	}
}

// emitEvent emits an event
func (c *DIContainer) emitEvent(event Event) {
	if !c.config.EnableEventSystem {
		return
	}

	if listeners, ok := c.eventListeners[event.Type]; ok {
		for _, listener := range listeners {
			go listener(event)
		}
	}

	if listeners, ok := c.eventListeners["*"]; ok {
		for _, listener := range listeners {
			go listener(event)
		}
	}
}

func contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
