package digext

import (
	"fmt"

	"go.uber.org/dig"
)

type digContainer interface {
	fmt.Stringer

	Provide(constructor any, opts ...dig.ProvideOption) error
	Invoke(function any, opts ...dig.InvokeOption) error
	Decorate(decorator any, opts ...dig.DecorateOption) error

	Scope(name string, opts ...dig.ScopeOption) *dig.Scope
}

type Container interface {
	fmt.Stringer

	Provide(constructor any, opts ...dig.ProvideOption) error
	MustProvide(constructor any, opts ...dig.ProvideOption)
	Provides(constructor ...any)

	Invoke(function any, opts ...dig.InvokeOption) error
	MustInvoke(function any, opts ...dig.InvokeOption)
	Invokes(functions ...any)

	Decorate(decorator any, opts ...dig.DecorateOption) error
	MustDecorate(decorator any, opts ...dig.DecorateOption)
	Decorates(decorators ...any)

	Scope(name string, opts ...dig.ScopeOption) Container
}
