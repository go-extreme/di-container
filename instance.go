package di_container

import (
	"context"
	"reflect"
)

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
		return c.createTransient(ctx, descriptor)
	default:
		return c.createTransient(ctx, descriptor)
	}
}

func (c *DIContainer) createSingleton(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	descriptor.mutex.RLock()
	instance := descriptor.Instance
	descriptor.mutex.RUnlock()

	if instance != nil {
		if c.config.EnableMetrics {
			descriptor.mutex.Lock()
			descriptor.AccessCount++
			descriptor.mutex.Unlock()
		}
		// Inject dependencies even for existing instances
		if err := c.injectDependencies(ctx, reflect.ValueOf(instance)); err != nil {
			return nil, err
		}
		return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
	}

	descriptor.mutex.Lock()
	if descriptor.Instance != nil {
		instance = descriptor.Instance
		if c.config.EnableMetrics {
			descriptor.AccessCount++
		}
		descriptor.mutex.Unlock()
		// Inject dependencies even for existing instances
		if err := c.injectDependencies(ctx, reflect.ValueOf(instance)); err != nil {
			return nil, err
		}
		return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
	}

	var err error
	if descriptor.ConstructorFunc != nil {
		instance, err = c.createFromConstructor(ctx, descriptor)
	} else if descriptor.Factory != nil {
		instance, err = descriptor.Factory(c)
	} else {
		instance = descriptor.Implementation
		if instance != nil {
			if err = c.injectDependencies(ctx, reflect.ValueOf(instance)); err != nil {
				descriptor.mutex.Unlock()
				return nil, err
			}
		}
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

	return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
}

func (c *DIContainer) createTransient(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	if descriptor.ConstructorFunc != nil {
		return c.createFromConstructor(ctx, descriptor)
	}

	if descriptor.Factory != nil {
		return descriptor.Factory(c)
	}

	if descriptor.Implementation == nil {
		return nil, &ImplementationNotProvidedError{ServiceType: descriptor.ServiceType}
	}

	implType := reflect.TypeOf(descriptor.Implementation)
	if implType.Kind() == reflect.Ptr {
		implType = implType.Elem()
	}

	instance := reflect.New(implType)

	if err := c.injectDependencies(ctx, instance); err != nil {
		return nil, err
	}

	result := instance.Interface()
	if c.config.EnableMetrics {
		descriptor.mutex.Lock()
		descriptor.AccessCount++
		descriptor.mutex.Unlock()
	}

	return result, c.runActivationCallbacks(result, descriptor.OnActivate)
}

func (c *DIContainer) createFactory(descriptor *ServiceDescriptor) (interface{}, error) {
	if descriptor.Factory == nil {
		return nil, &FactoryNotProvidedError{ServiceType: descriptor.ServiceType}
	}

	instance, err := descriptor.Factory(c)
	if err != nil {
		return nil, err
	}

	if c.config.EnableMetrics {
		descriptor.mutex.Lock()
		descriptor.AccessCount++
		descriptor.mutex.Unlock()
	}
	return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
}

func (c *DIContainer) createLazy(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	descriptor.mutex.RLock()
	instance := descriptor.Instance
	descriptor.mutex.RUnlock()

	if instance != nil {
		if c.config.EnableMetrics {
			descriptor.mutex.Lock()
			descriptor.AccessCount++
			descriptor.mutex.Unlock()
		}
		return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
	}

	descriptor.mutex.Lock()
	if descriptor.Instance != nil {
		instance = descriptor.Instance
		if c.config.EnableMetrics {
			descriptor.AccessCount++
		}
		descriptor.mutex.Unlock()
		return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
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

	return instance, c.runActivationCallbacks(instance, descriptor.OnActivate)
}

func (c *DIContainer) createFromConstructor(ctx context.Context, descriptor *ServiceDescriptor) (interface{}, error) {
	if descriptor.ConstructorFunc == nil {
		return nil, &ConstructorNotProvidedError{ServiceType: descriptor.ServiceType}
	}

	constructorValue := reflect.ValueOf(descriptor.ConstructorFunc)
	constructorType := constructorValue.Type()

	args := make([]reflect.Value, constructorType.NumIn())
	for i := 0; i < constructorType.NumIn(); i++ {
		paramType := constructorType.In(i)

		if paramType.Implements(reflect.TypeOf((*context.Context)(nil)).Elem()) {
			args[i] = reflect.ValueOf(ctx)
			continue
		}

		param, err := c.ResolveWithContext(ctx, paramType)
		if err != nil {
			return nil, &ParameterResolutionError{ParameterIndex: i, ParameterType: paramType, Cause: err}
		}
		args[i] = reflect.ValueOf(param)
	}

	results := constructorValue.Call(args)

	if len(results) > 1 && !results[len(results)-1].IsNil() {
		err := results[len(results)-1].Interface().(error)
		return nil, &ConstructorExecutionError{Cause: err}
	}

	return results[0].Interface(), nil
}

func (c *DIContainer) runActivationCallbacks(instance interface{}, callbacks []ActivationFunc) error {
	for _, callback := range callbacks {
		if err := callback(instance); err != nil {
			return err
		}
	}
	return nil
}
