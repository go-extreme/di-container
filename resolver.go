package di_container

import (
	"context"
	"reflect"
)

// Resolve resolves a service
func (c *DIContainer) Resolve(serviceType interface{}) (interface{}, error) {
	ctx := withResolutionContext(context.Background(), &resolutionContext{stack: make([]string, 0)})
	return c.ResolveWithContext(ctx, serviceType)
}

// ResolveWithContext resolves a service with context
func (c *DIContainer) ResolveWithContext(ctx context.Context, serviceType interface{}) (interface{}, error) {
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	c.mutex.RLock()
	if ctx.Err() != nil {
		c.mutex.RUnlock()
		return nil, ctx.Err()
	}

	serviceTypeReflect := c.getServiceType(serviceType)
	descriptors, exists := c.services[serviceTypeReflect]

	if !exists || len(descriptors) == 0 {
		c.mutex.RUnlock()
		return nil, &ServiceNotFoundError{ServiceType: serviceTypeReflect}
	}

	descriptor := descriptors[0]
	c.mutex.RUnlock()

	newCtx, err := c.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	instance, err := c.createInstance(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	instance = c.applyDecorators(instance, serviceTypeReflect, "")

	if c.config.EnableEventSystem {
		c.emitEvent(Event{Type: EventServiceResolved, ServiceID: descriptor.ServiceName, Data: instance})
	}

	return instance, nil
}

// ResolveByName resolves a service by name
func (c *DIContainer) ResolveByName(name string) (interface{}, error) {
	return c.ResolveByNameWithContext(context.Background(), name)
}

// ResolveByNameWithContext resolves a service by name with context
func (c *DIContainer) ResolveByNameWithContext(ctx context.Context, name string) (interface{}, error) {
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	c.mutex.RLock()
	descriptor, exists := c.servicesByName[name]
	c.mutex.RUnlock()

	if !exists {
		return nil, &ServiceNotFoundError{ServiceName: name}
	}

	newCtx, err := c.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	instance, err := c.createInstance(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	instance = c.applyDecorators(instance, descriptor.ServiceType, name)

	if c.config.EnableEventSystem {
		c.emitEvent(Event{Type: EventServiceResolved, ServiceID: name, Data: instance})
	}

	return instance, nil
}

// ResolveAll resolves all services of a given type
func (c *DIContainer) ResolveAll(serviceType interface{}) ([]interface{}, error) {
	ctx := withResolutionContext(context.Background(), &resolutionContext{stack: make([]string, 0)})

	c.mutex.RLock()
	serviceTypeReflect := c.getServiceType(serviceType)
	descriptors, exists := c.services[serviceTypeReflect]
	c.mutex.RUnlock()

	if !exists || len(descriptors) == 0 {
		return []interface{}{}, nil
	}

	instances := make([]interface{}, 0, len(descriptors))
	for _, descriptor := range descriptors {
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

func (c *DIContainer) applyDecorators(instance interface{}, serviceType reflect.Type, name string) interface{} {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if name != "" {
		if decorators, exists := c.decoratorsByName[name]; exists {
			for _, decorator := range decorators {
				if decoratorFunc := reflect.ValueOf(decorator); decoratorFunc.Kind() == reflect.Func {
					if results := decoratorFunc.Call([]reflect.Value{reflect.ValueOf(instance)}); len(results) > 0 {
						instance = results[0].Interface()
					}
				}
			}
		}
	}

	if decorators, exists := c.decorators[serviceType]; exists {
		for _, decorator := range decorators {
			if decoratorFunc := reflect.ValueOf(decorator); decoratorFunc.Kind() == reflect.Func {
				if results := decoratorFunc.Call([]reflect.Value{reflect.ValueOf(instance)}); len(results) > 0 {
					instance = results[0].Interface()
				}
			}
		}
	}

	return instance
}
