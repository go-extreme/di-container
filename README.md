# Advanced Dependency Injection Container for Go

This package provides a powerful, feature-rich dependency injection container for Go applications. It supports various
service lifecycles, named services, constructor injection, method injection, service decoration, and much more.

## Features

- **Multiple Registration Methods**:
    - Type-based registration
    - Name-based registration
    - Constructor-based registration
    - Factory-based registration

- **Service Lifecycles**:
    - **Singleton**: Single instance shared across the container
    - **Transient**: New instance created on each resolution
    - **Scoped**: Single instance per scope
    - **Factory**: Instance created by a factory function
    - **Lazy**: Instance created only when first requested

- **Injection Methods**:
    - Field injection via struct tags
    - Constructor injection
    - Method injection

- **Advanced Features**:
    - Service decoration/middleware
    - Service tagging and retrieval by tag
    - Lifecycle hooks (OnActivate, OnDeactivate)
    - Circular dependency detection
    - Auto-wiring capability
    - Scoped services
    - Service validation
    - Service event system
    - Service replacement/override
    - Metrics collection

## Installation

```bash
go get github.com/go-extreme/di-container
```

## Basic Usage

```go
package main

import (
	"fmt"
	"github.com/go-extreme/di-container"
)

// Define an interface
type Logger interface {
	Log(message string)
}

// Implement the interface
type ConsoleLogger struct {
	Prefix string
}

func (l *ConsoleLogger) Log(message string) {
	fmt.Printf("[%s] %s\n", l.Prefix, message)
}

func main() {
	// Create a new container
	c := container.NewContainer()

	// Register a service
	c.RegisterSingleton((*Logger)(nil), &ConsoleLogger{Prefix: "INFO"})

	// Resolve the service
	logger, err := c.Resolve((*Logger)(nil))
	if err != nil {
		panic(err)
	}

	// Use the service
	logger.(Logger).Log("Hello, world!")
}
```

## Advanced Usage

### Registration Methods

#### Type-based Registration

```go
// Register a singleton service
c.RegisterSingleton((*Logger)(nil), &ConsoleLogger{})

// Register a transient service
c.RegisterTransient((*UserRepository)(nil), &DefaultUserRepository{})

// Register a scoped service
c.RegisterScoped((*DbContext)(nil), &AppDbContext{})

// Register a lazy service
c.RegisterLazy((*ExpensiveService)(nil), &DefaultExpensiveService{})
```

#### Name-based Registration

```go
// Register a named singleton service
c.RegisterSingletonWithName("mainLogger", (*Logger)(nil), &ConsoleLogger{})

// Register a named transient service
c.RegisterTransientWithName("userRepo", (*UserRepository)(nil), &DefaultUserRepository{})
```

#### Constructor Registration

```go
// Register a service with a constructor function
c.RegisterConstructor((*UserService)(nil), NewUserService)

// Define a constructor function
func NewUserService(repo UserRepository, logger Logger) (UserService, error) {
return &DefaultUserService{
Repository: repo,
Logger:     logger,
}, nil
}
```

#### Factory Registration

```go
// Register a factory service
c.RegisterFactory((*Config)(nil), createConfig)

// Define a factory function
func createConfig(c container.Container) (interface{}, error) {
// Load configuration from file or environment
return &AppConfig{ /* ... */ }, nil
}
```

### Dependency Injection

#### Field Injection

```go
// Define a struct with injected fields
type UserService struct {
Repository UserRepository `inject:"true"`                   // Inject by type
Logger     Logger         `inject:"true" name:"mainLogger"` // Inject by name
}
```

#### Constructor Injection

```go
// Register a service with constructor injection
c.RegisterConstructor((*UserService)(nil), NewUserService)

// Constructor with injected dependencies
func NewUserService(repo UserRepository, logger Logger) (UserService, error) {
return &DefaultUserService{
Repository: repo,
Logger:     logger,
}, nil
}
```

### Service Resolution

#### Resolve by Type

```go
// Resolve a service by type
userService, err := c.Resolve((*UserService)(nil))
if err != nil {
// Handle error
}

// Use the service
userService.(UserService).GetUser(1)
```

#### Resolve by Name

```go
// Resolve a service by name
logger, err := c.ResolveByName("mainLogger")
if err != nil {
// Handle error
}

// Use the service
logger.(Logger).Log("Hello")
```

#### Resolve All Implementations

```go
// Resolve all services of a type
loggers, err := c.ResolveAll((*Logger)(nil))
if err != nil {
// Handle error
}

// Use the services
for _, logger := range loggers {
logger.(Logger).Log("Hello")
}
```

### Scopes

```go
// Create a scope
scope := c.CreateScope()

// Resolve a scoped service
dbContext, err := scope.Resolve((*DbContext)(nil))
if err != nil {
// Handle error
}

// Use the service
dbContext.(DbContext).Query("SELECT * FROM users")

// Dispose the scope when done
scope.Dispose()
```

### Service Decoration

```go
// Register a service
c.RegisterSingleton((*Logger)(nil), &ConsoleLogger{})

// Add a decorator
c.AddDecorator((*Logger)(nil), func (logger Logger) Logger {
return &LoggerDecorator{inner: logger}
})

// Define a decorator
type LoggerDecorator struct {
inner Logger
}

func (d *LoggerDecorator) Log(message string) {
fmt.Print("DECORATED: ")
d.inner.Log(message)
}
```

### Service Tagging

```go
// Register services
c.RegisterSingleton((*Logger)(nil), &ConsoleLogger{})
c.RegisterSingletonWithName("fileLogger", (*Logger)(nil), &FileLogger{})

// Add tags
c.AddTag((*Logger)(nil), "logging")
c.AddTagByName("fileLogger", "file-io")

// Get services by tag
loggers, err := c.GetByTag("logging")
if err != nil {
// Handle error
}

// Use the services
for _, logger := range loggers {
logger.(Logger).Log("Hello")
}
```

### Lifecycle Hooks

```go
// Add activation hook
c.OnActivation((*DbContext)(nil), func (instance interface{}) error {
fmt.Println("DbContext activated")
return instance.(DbContext).Connect()
})

// Add deactivation hook
c.OnDeactivation((*DbContext)(nil), func (instance interface{}) error {
fmt.Println("DbContext deactivated")
return instance.(DbContext).Disconnect()
})
```

### Container Configuration

```go
// Create a container with custom configuration
config := container.DefaultContainerConfig()
config.EnableCircularDetection = true
config.EnableAutoWiring = true
config.EnableMetrics = true
config.DefaultLifecycle = container.Singleton

c := container.NewContainerWithConfig(config)
```

## Container Configuration Options

| Option                     | Description                                                   | Default     |
|----------------------------|---------------------------------------------------------------|-------------|
| `EnableAutoWiring`         | Automatically wire dependencies without explicit registration | `true`      |
| `EnableCircularDetection`  | Detect circular dependencies                                  | `true`      |
| `DefaultLifecycle`         | Default lifecycle for services                                | `Singleton` |
| `MaxRecursionDepth`        | Maximum recursion depth for dependency resolution             | `100`       |
| `EnableMetrics`            | Collect metrics about service usage                           | `true`      |
| `EnableValidation`         | Validate services after creation                              | `true`      |
| `EnableServiceReplacement` | Allow replacing existing services                             | `true`      |
| `EnableEventSystem`        | Enable service events                                         | `true`      |
| `DefaultScope`             | Default scope name                                            | `"default"` |
| `EnableLazyLoading`        | Enable lazy loading of services                               | `true`      |

## Debugging and Diagnostics

### Pretty Print

```go
// Print container information
c.PrettyPrint()
```

### Instance Information

```go
// Get information about a service instance
info, err := c.GetInstanceInfo((*Logger)(nil))
if err != nil {
// Handle error
}

fmt.Println("Address:", info.Address)
fmt.Println("Type:", info.Type)
fmt.Println("Created at:", info.CreatedAt)
fmt.Println("Access count:", info.AccessCount)
```

## Best Practices

1. **Register services by interface**: This promotes loose coupling and makes it easier to replace implementations.

2. **Use constructor injection when possible**: Constructor injection makes dependencies explicit and ensures they are
   available when the service is created.

3. **Dispose of scopes**: Always dispose of scopes when they are no longer needed to free up resources.

4. **Use appropriate lifecycles**: Choose the right lifecycle for each service based on its requirements:
    - Use `Singleton` for stateless services or services that manage their own state.
    - Use `Transient` for stateful services that should not be shared.
    - Use `Scoped` for services that should be shared within a specific scope (e.g., a request).
    - Use `Factory` for services that require complex initialization.
    - Use `Lazy` for services that are expensive to create and may not be used.

5. **Avoid circular dependencies**: Design your services to avoid circular dependencies, which can lead to runtime
   errors.

6. **Use tags for categorization**: Tags are useful for grouping related services and retrieving them together.

7. **Add lifecycle hooks for resource management**: Use activation and deactivation hooks to manage resources properly.

8. **Unit testing passed
## License

This project is licensed under the MIT License - see the LICENSE file for details.