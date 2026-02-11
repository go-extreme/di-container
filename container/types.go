package container

import (
	_ "context"
	"reflect"
	"sync"
	"time"
)

// Lifecycle represents the lifecycle of a service
type Lifecycle int

const (
	Singleton Lifecycle = iota + 1
	Transient
	Scoped
	Factory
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

// DIContainer represents a DI container
type DIContainer struct {
	Container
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
