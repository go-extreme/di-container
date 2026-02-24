package di_container

import (
	"context"
	"reflect"
	"unsafe"
)

// injectDependencies injects dependencies into an instance
func (c *DIContainer) injectDependencies(ctx context.Context, instance reflect.Value) error {
	if _, ok := ctx.Value(resolutionContextKey{}).(*resolutionContext); !ok {
		ctx = withResolutionContext(ctx, &resolutionContext{stack: make([]string, 0)})
	}

	if instance.Kind() == reflect.Ptr {
		instance = instance.Elem()
	}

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

		if field.Tag.Get(TagInject) == TagValueTrue || field.Tag.Get(TagDI) == TagValueTrue {
			if err := c.injectField(ctx, instance.Field(i), field); err != nil {
				return err
			}
		}
	}

	// Method injection for PostConstruct
	return c.injectPostConstruct(ctx, instance, instanceType)
}

// Inject injects dependencies into an existing instance
func (c *DIContainer) Inject(instance interface{}) error {
	ctx := withResolutionContext(context.Background(), &resolutionContext{stack: make([]string, 0)})
	return c.injectDependencies(ctx, reflect.ValueOf(instance))
}

func (c *DIContainer) injectField(ctx context.Context, fieldValue reflect.Value, field reflect.StructField) error {
	fieldType := field.Type
	injectName := field.Tag.Get(TagName)

	var dependency interface{}
	var err error

	if injectName != "" {
		dependency, err = c.ResolveByNameWithContext(ctx, injectName)
	} else {
		dependency, err = c.ResolveWithContext(ctx, fieldType)
	}

	if dependency == nil && err != nil {
		dependency, err = c.ResolveByNameWithContext(ctx, c.DefaultName(fieldType))
		if err != nil || dependency == nil {
			if !c.config.EnableAutoWiring {
				return err
			}
			return nil
		}
	}

	if err != nil {
		if _, ok := err.(*CircularDependencyError); ok {
			return err
		}
		if !c.config.EnableAutoWiring {
			return err
		}
		return nil
	}

	// Use unsafe to set unexported fields
	if fieldValue.CanSet() {
		fieldValue.Set(reflect.ValueOf(dependency))
	} else {
		// Force set unexported field using unsafe
		fieldValue = reflect.NewAt(fieldValue.Type(), unsafe.Pointer(fieldValue.UnsafeAddr())).Elem()
		fieldValue.Set(reflect.ValueOf(dependency))
	}
	return nil
}

func (c *DIContainer) injectPostConstruct(ctx context.Context, instance reflect.Value, instanceType reflect.Type) error {
	for i := 0; i < instance.NumMethod(); i++ {
		method := instanceType.Method(i)
		if method.Name != MethodPostConstruct {
			continue
		}

		methodValue := instance.Method(i)
		methodType := methodValue.Type()

		args := make([]reflect.Value, methodType.NumIn())
		for j := 0; j < methodType.NumIn(); j++ {
			paramType := methodType.In(j)

			if paramType.Implements(reflect.TypeOf((*context.Context)(nil)).Elem()) {
				args[j] = reflect.ValueOf(ctx)
				continue
			}

			param, err := c.ResolveWithContext(ctx, paramType)
			if err != nil {
				return err
			}
			args[j] = reflect.ValueOf(param)
		}

		methodValue.Call(args)
	}
	return nil
}
