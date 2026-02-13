package di_container

import "context"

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

// checkCircularDep checks for circular dependencies using the context-specific stack
func (c *DIContainer) checkCircularDep(ctx context.Context, descriptor *ServiceDescriptor) (context.Context, error) {
	if c.config.EnableCircularDetection {
		serviceID := getServiceID(descriptor)
		rc := getResolutionContext(ctx)

		if rc.contains(serviceID) {
			return ctx, &CircularDependencyError{DependencyChain: append(rc.getCopy(), serviceID)}
		}

		newRC := &resolutionContext{stack: make([]string, len(rc.stack)+1)}
		copy(newRC.stack, rc.stack)
		newRC.stack[len(rc.stack)] = serviceID

		return withResolutionContext(ctx, newRC), nil
	}
	return ctx, nil
}

// getServiceID returns a unique identifier for a service descriptor
func getServiceID(descriptor *ServiceDescriptor) string {
	if descriptor.ServiceName != "" {
		return descriptor.ServiceName
	}
	return descriptor.ServiceType.String()
}
