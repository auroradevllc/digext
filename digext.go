package digext

import "go.uber.org/dig"

var (
	_ Container = (*containerWrapper)(nil)
)

// ErrorFunc handles errors invoked by Must* and Provides/Invokes/Decorates calls
type ErrorFunc func(err error)

// New creates a new container with the default error handler (panic)
func New(opt ...dig.Option) Container {
	return &containerWrapper{
		scope: dig.New(opt...),
		errorFunc: func(err error) {
			panic(err)
		},
	}
}

// NewWithError creates a new container with the specified error handler
// While I prefer to use the Option pattern, the way dig's library is setup does not allow us
// to add another option to do this.
func NewWithError(err ErrorFunc, opt ...dig.Option) Container {
	return &containerWrapper{
		scope:     dig.New(opt...),
		errorFunc: err,
	}
}

type containerWrapper struct {
	// dig uses a scope for everything, so we just use an interface which maps to the base funcs
	scope digContainer

	errorFunc ErrorFunc
}

// Provide teaches the container how to build values of one or more types and
// expresses their dependencies.
//
// The first argument of Provide is a function that accepts zero or more
// parameters and returns one or more results. The function may optionally
// return an error to indicate that it failed to build the value. This
// function will be treated as the constructor for all the types it returns.
// This function will be called AT MOST ONCE when a type produced by it, or a
// type that consumes this function's output, is requested via Invoke. If the
// same types are requested multiple times, the previously produced value will
// be reused.
//
// Provide accepts argument types or dig.In structs as dependencies, and
// separate return values or dig.Out structs for results.
func (c *containerWrapper) Provide(constructor any, opts ...dig.ProvideOption) error {
	return c.scope.Provide(constructor, opts...)
}

// MustProvide invokes Provide, and then checks the error
func (c *containerWrapper) MustProvide(constructor any, opts ...dig.ProvideOption) {
	err := c.scope.Provide(constructor, opts...)

	if err != nil {
		c.errorFunc(err)
	}
}

// Provides runs all constructors through MustProvide, checking errors as it goes
func (c *containerWrapper) Provides(constructors ...any) {
	for _, constructor := range constructors {
		c.MustProvide(constructor)
	}
}

// Invoke runs the given function after instantiating its dependencies.
//
// Any arguments that the function has are treated as its dependencies. The
// dependencies are instantiated in an unspecified order along with any
// dependencies that they might have.
//
// The function may return an error to indicate failure. The error will be
// returned to the caller as-is.
//
// If the [RecoverFromPanics] option was given to the container and a panic
// occurs when invoking, a [PanicError] with the panic contained will be
// returned. See [PanicError] for more info.
func (c *containerWrapper) Invoke(constructor any, opts ...dig.InvokeOption) error {
	return c.scope.Invoke(constructor, opts...)
}

// MustInvoke invokes the function, then checks the error
func (c *containerWrapper) MustInvoke(function any, opts ...dig.InvokeOption) {
	err := c.scope.Invoke(function, opts...)

	if err != nil {
		c.errorFunc(err)
	}
}

// Invokes runs all functions through MustInvoke, checking errors as it goes
func (c *containerWrapper) Invokes(functions ...any) {
	for _, function := range functions {
		c.MustInvoke(function)
	}
}

// Decorate provides a decorator for a type that has already been provided in the Container.
// Decorations at this level affect all scopes of the container.
// See Scope.Decorate for information on how to use this method.
func (c *containerWrapper) Decorate(decorator any, opts ...dig.DecorateOption) error {
	return c.scope.Decorate(decorator, opts...)
}

// MustDecorate decorates, then checks the error
func (c *containerWrapper) MustDecorate(decorator any, opts ...dig.DecorateOption) {
	err := c.scope.Decorate(decorator, opts...)

	if err != nil {
		c.errorFunc(err)
	}
}

// Decorates runs all decorators through MustDecorate, checking errors as it goes
func (c *containerWrapper) Decorates(decorators ...any) {
	for _, decorator := range decorators {
		c.MustDecorate(decorator)
	}
}

// Scope creates a new Container with the given name and options from current Scope.
// Any constructors that the current Scope knows about, as well as any modifications
// made to it in the future will be propagated to the child scope.
// However, no modifications made to the child scope being created will be propagated
// to the parent Scope.
func (c *containerWrapper) Scope(name string, opts ...dig.ScopeOption) Container {
	s := c.scope.Scope(name, opts...)

	return &containerWrapper{
		scope:     s,
		errorFunc: c.errorFunc,
	}
}

// String returns a string representation of this Container
func (c *containerWrapper) String() string {
	return c.scope.String()
}
