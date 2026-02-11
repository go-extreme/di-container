package container

// Tag names
const (
	TagInject = "inject"
	TagDI     = "di"
	TagName   = "name"
)

// Tag values
const (
	TagValueTrue = "true"
)

// Method names
const (
	MethodPostConstruct = "PostConstruct"
)

// Key prefixes
const (
	KeyPrefixName  = "name:"
	KeyPrefixScope = "scope-"
)

// Event types
const (
	EventServiceRegistered  = "ServiceRegistered"
	EventServiceResolved    = "ServiceResolved"
	EventScopeCreated       = "ScopeCreated"
	EventContainerDisposed  = "ContainerDisposed"
)

// Display strings
const (
	DisplayNone            = "None"
	DisplayUnknown         = "Unknown"
	DisplayUnnamed         = "Unnamed"
	DisplayNotInstantiated = "Not instantiated"
)

// Table headers
var (
	TableHeaderContainer = []string{"Service Type", "Name", "Instance", "Life Cycle", "Address", "Value", "Dependencies", "Tags", "Access Count"}
	TableHeaderScope     = []string{"Service Type", "Name", "Instance", "Life Cycle", "Address", "Value", "Dependencies"}
)

// Error messages
const (
	ErrMsgMustBeFunction                = "must be a function"
	ErrMsgMustReturnAtLeastOneValue     = "must return at least one value"
	ErrMsgLastReturnMustBeError         = "last return value must be error if it returns more than one value"
)
