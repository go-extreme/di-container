package di_container

import (
	"context"
	"reflect"
	"sync"
)

// ScopeImpl represents a scope implementation
type ScopeImpl struct {
	Scope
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
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	serviceTypeReflect := s.parent.getServiceType(serviceType)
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

	var descriptor *ServiceDescriptor
	for _, d := range descriptors {
		if d.Lifecycle == Scoped {
			descriptor = d
			break
		}
	}

	if descriptor == nil {
		descriptor = descriptors[0]
	}

	if descriptor.Lifecycle != Scoped {
		return s.parent.ResolveWithContext(ctx, serviceType)
	}

	newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	instance, err = s.parent.createTransient(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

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
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	serviceKey := KeyPrefixName + name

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

	if descriptor.Lifecycle != Scoped {
		return s.parent.ResolveByNameWithContext(ctx, name)
	}

	newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
	if err != nil {
		return nil, err
	}

	instance, err = s.parent.createTransient(newCtx, descriptor)
	if err != nil {
		return nil, err
	}

	s.mutex.Lock()
	s.instances[serviceKey] = instance
	s.mutex.Unlock()

	return instance, nil
}

// ResolveAll resolves all services of a given type within the scope
func (s *ScopeImpl) ResolveAll(serviceType interface{}) ([]interface{}, error) {
	ctx := withResolutionContext(context.Background(), &resolutionContext{stack: make([]string, 0)})

	serviceTypeReflect := s.parent.getServiceType(serviceType)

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
			serviceKey := descriptor.ServiceType.String()
			if descriptor.ServiceName != "" {
				serviceKey = KeyPrefixName + descriptor.ServiceName
			}

			s.mutex.RLock()
			instance, exists = s.instances[serviceKey]
			s.mutex.RUnlock()

			if !exists {
				newCtx, err := s.parent.checkCircularDep(ctx, descriptor)
				if err != nil {
					return nil, err
				}

				instance, err = s.parent.createTransient(newCtx, descriptor)
				if err != nil {
					return nil, err
				}

				s.mutex.Lock()
				s.instances[serviceKey] = instance
				s.mutex.Unlock()
			}
		} else {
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

	instances := make(map[string]interface{})
	for k, v := range s.instances {
		instances[k] = v
	}

	s.instances = make(map[string]interface{})
	s.mutex.Unlock()

	for _, instance := range instances {
		if descriptor, ok := s.parent.getDescriptorForInstance(instance); ok {
			for _, callback := range descriptor.OnDeactivate {
				_ = callback(instance)
			}
		}

		if disposable, ok := instance.(interface{ Dispose() }); ok {
			disposable.Dispose()
		}
	}

	s.parent.mutex.Lock()
	delete(s.parent.scopes, s.id)
	s.parent.mutex.Unlock()
}

func (c *DIContainer) getDescriptorForInstance(instance interface{}) (*ServiceDescriptor, bool) {
	instanceType := reflect.TypeOf(instance)

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if descriptors, ok := c.services[instanceType]; ok && len(descriptors) > 0 {
		return descriptors[0], true
	}

	for _, descriptors := range c.services {
		for _, descriptor := range descriptors {
			if descriptor.Instance == instance {
				return descriptor, true
			}
		}
	}

	return nil, false
}

// GetInstanceInfo returns instance information in the scope
func (s *ScopeImpl) GetInstanceInfo(serviceType interface{}) (InstanceInfo, error) {
	instance, err := s.Resolve(serviceType)
	if err != nil {
		return InstanceInfo{}, err
	}
	return s.parent.getInstanceInfo(instance), nil
}

func (c *DIContainer) getInstanceInfo(instance interface{}) InstanceInfo {
	// Simplified version - full implementation in info.go if needed
	return InstanceInfo{
		Type:  reflect.TypeOf(instance),
		Value: instance,
	}
}
