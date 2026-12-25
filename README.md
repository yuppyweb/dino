# 🦕 Dino

[![Go Version](https://img.shields.io/github/go-mod/go-version/yuppyweb/dino)](https://github.com/yuppyweb/dino)
[![License: MIT](https://img.shields.io/badge/License-MIT-violet.svg)](https://opensource.org/licenses/MIT)

**Dino** is a small dependency injection container for Go. Register ready values with `Provide`, lazy constructors with `Factory`, and fill a struct or call a function with `Satisfy`.

## ✨ Features

✅ **Small DI Interface** — `Provide`, `Factory`, and `Satisfy` cover registration and resolution  
✅ **Ready Values** — `Provide` stores an instance under its concrete type  
✅ **Lazy Factories** — `Factory` runs on first resolve and caches the result  
✅ **Multiple Factory Outputs** — One function can register several distinct types  
✅ **Tagged Dependencies** — The same type can be registered under different tags  
✅ **Struct Injection** — `Satisfy` fills exported zero fields of a pointer to struct  
✅ **Function Invocation** — `Satisfy` resolves arguments and calls a function  
✅ **Factory Errors** — A non-nil error from a factory is returned to the caller  
✅ **Cycle Detection** — A factory dependency cycle fails with `ErrKeyLocked`  
✅ **Exclusive Satisfy** — A concurrent `Satisfy` returns `ErrSatisfyLocked`

## 🎯 Core Idea

Application code registers dependencies on a `DI` container. `Satisfy` looks up each required value by exact type and tag. A missing provider is resolved from a factory when one is registered for that key.

```
┌─ Your Application
│
├─ dino.DI
│  • Provide  — store a ready value
│  • Factory  — register a constructor
│  • Satisfy  — inject a struct or call a function
│
├─ Lookup key: exact type + tag
│  • default tag is empty
│  • inject:"primary" selects a tagged value
│  • inject:"-" skips the field
│
└─ Resolve order:
   • provided value
   • otherwise factory for that key
   • factory result is cached as a provider
```

## 📦 Installation

```bash
go get github.com/yuppyweb/dino
```

## 🚀 Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/yuppyweb/dino"
)

type Database struct {
    ConnectionString string
}

type UserService struct {
    DB *Database
}

func main() {
    di, err := dino.New()
    if err != nil {
        log.Fatal(err)
    }

    if err := di.Factory(func() *Database {
        return &Database{
            ConnectionString: "localhost:5432",
        }
    }); err != nil {
        log.Fatal(err)
    }

    service := &UserService{}
    if err := di.Satisfy(service); err != nil {
        log.Fatal(err)
    }

    fmt.Println(service.DB.ConnectionString) // Output: localhost:5432
}
```

## 📖 Core Components

### DI Interface 📋

```go
type DI interface {
    Provide(val any, tags ...string) error
    Factory(fn any, tags ...string) error
    Satisfy(target any, tags ...string) error
}
```

`New` returns a `DI`. The concrete container type is not exported. Without options, `New` creates in-memory registries for providers and factories.

Lookup uses the exact `reflect.Type` of the stored value and a tag. The default tag is empty. Types are matched by equality: a `*ConsoleLogger` fills a field of type `*ConsoleLogger`. A field of type `Logger` needs a provider or factory whose type is `Logger`.

### Provide 📌

`Provide` stores a ready value. The key type is the concrete dynamic type of `val`. Passing a `Logger` variable that holds `*ConsoleLogger` registers `*ConsoleLogger`.

A nil value, including a typed nil pointer, returns `ErrProvideValueNil`. The reserved tag `"-"` returns `ErrInjectSkipTag`. Repeated tags return `ErrDuplicateTag`. Registering a type and tag that already exist as a provider or factory returns `ErrRegistryKeyExists`.

Several tags register the same value under each tag. Tags are stored as given: `" primary"` and `"primary"` are different keys.

```go
config := &Config{DatabaseURL: "localhost:5432"}
if err := di.Provide(config); err != nil {
    log.Fatal(err)
}

logger := &Logger{}
if err := di.Provide(logger, "app", "audit"); err != nil {
    log.Fatal(err)
}
```

### Factory 🏭

`Factory` registers a constructor. The value must be a non-nil function. At least one output must have a type other than the `error` interface. Two remaining outputs of the same type return `ErrEqualTypes`. An output whose type is exactly `error` is ignored during registration.

A concrete type that implements `error`, such as a struct with an `Error` method, is a regular output. It is registered as a provider type. `Satisfy` treats that value as a dependency, even when the value is a non-nil error.

The factory is not called at registration. The first `Satisfy` that needs one of its output types resolves the factory arguments, calls the function, and stores each non-nil, non-error result as a provider. Later lookups reuse that cached value.

Factory arguments are resolved with the same tag as the requested key. If the factory is registered under several tags, resolving one tag caches the result only under that tag. A later lookup of another tag calls the factory again and stores a separate instance.

A non-nil `error` returned by the factory is returned from `Satisfy`. A typed nil stored in an `error` result, such as `var err *MyError; return db, err`, is also treated as a non-nil error. Return a nil `error` interface: `return db, nil`. If the factory fails, the result is not cached; a later `Satisfy` calls the factory again.

If every output is nil, `Satisfy` returns `ErrFactoryOutputNotRegistered`. If the requested type is missing from the non-nil outputs, `Satisfy` returns `ErrFactoryOutputNotEqualType`.

A factory may call `Provide` or `Factory` on the same container. A factory that calls `Satisfy` receives `ErrSatisfyLocked`, because `Satisfy` is already running.

```go
if err := di.Provide(&Config{Port: 8080}); err != nil {
    log.Fatal(err)
}

if err := di.Factory(func(cfg *Config) *Server {
    return &Server{Port: cfg.Port}
}); err != nil {
    log.Fatal(err)
}

if err := di.Factory(func() (*Database, *Cache, error) {
    return &Database{}, &Cache{}, nil
}); err != nil {
    log.Fatal(err)
}
```

To inject an interface, register a factory whose declared return type is that interface:

```go
if err := di.Factory(func() Logger {
    return &ConsoleLogger{}
}); err != nil {
    log.Fatal(err)
}
```

### Satisfy 💉

`Satisfy` accepts a pointer to struct or a function. Any other target returns `ErrSatisfyExpected`. A nil target, including a typed nil pointer, returns `ErrTargetNil`. At most one tag is allowed; more than one returns `ErrSatisfyMaxOneTag`. The reserved tag `"-"` returns `ErrInjectSkipTag`.

Only one `Satisfy` may run at a time on the same container. A concurrent call returns `ErrSatisfyLocked`. Build the graph with `Satisfy` during startup, then use the constructed values.

#### Struct Injection

`Satisfy` walks exported fields of the pointed-to struct:

- unexported fields are left unchanged
- non-zero fields are left unchanged
- `inject:"-"` skips the field
- a non-empty `inject` tag selects that tag
- an empty `inject` tag uses the tag passed to `Satisfy`

Each remaining field is resolved by the field's exact type. Nested structs are not filled recursively: a field of type `*Service` looks up `*Service` in the container. An embedded struct is a field of the embedded type: `Satisfy` looks up that type and leaves the inner fields unchanged unless the embedded value itself is provided.

Every exported zero field is resolved, including `int`, `string`, and other primitives. Provide those values, set the fields before `Satisfy`, or mark them with `inject:"-"`.

Fields are assigned only after every lookup succeeds. If a later field fails, earlier fields stay unchanged.

```go
type App struct {
    DB      *Database
    Cache   *Cache
    Primary *Database `inject:"primary"`
    Replica *Database `inject:"replica"`
    Port    int       `inject:"-"`
}

app := &App{Port: 8080}
if err := di.Satisfy(app); err != nil {
    log.Fatal(err)
}
```

A tag passed to `Satisfy` is the fallback for fields without an `inject` tag:

```go
type Worker struct {
    Primary *Database `inject:"primary"`
    Session *Database
}

if err := di.Satisfy(&Worker{}, "session"); err != nil {
    log.Fatal(err)
}
```

#### Function Invocation

When the target is a function, `Satisfy` resolves each argument by exact type and the `Satisfy` tag, then calls the function. A variadic function receives a provided slice of the element type.

If the function returns a non-nil `error`, `Satisfy` returns that error. A typed nil stored in an `error` result is also returned. Other return values are ignored. Only a result whose type is exactly `error` is inspected.

```go
if err := di.Provide([]int{1, 2, 3}); err != nil {
    log.Fatal(err)
}

err := di.Satisfy(func(cfg *Config, values ...int) error {
    fmt.Println(cfg.Port, values)
    return nil
})
```

## 🏷️ Tagged Dependencies

Use tags to register several values of the same type. Tags are compared as exact strings, including spaces.

```go
if err := di.Factory(func() *Database {
    return &Database{ConnectionString: "primary:5432"}
}, "primary"); err != nil {
    log.Fatal(err)
}

if err := di.Factory(func() *Database {
    return &Database{ConnectionString: "replica:5432"}
}, "replica"); err != nil {
    log.Fatal(err)
}

type App struct {
    PrimaryDB *Database `inject:"primary"`
    ReplicaDB *Database `inject:"replica"`
}
```

## ⚙️ Options

`WithProvidersRegistry` and `WithFactoriesRegistry` replace the default registries. A nil registry returns `ErrProvidersRegistryNil` or `ErrFactoriesRegistryNil`. A nil option returns `ErrOptionNil`.

`Option` is a function on the unexported container type. Application code uses the options provided by this package.

```go
providers := dino.NewRegistry()
factories := dino.NewRegistry()

di, err := dino.New(
    dino.WithProvidersRegistry(providers),
    dino.WithFactoriesRegistry(factories),
)
```

Custom registries must store `reflect.Value` entries under `RegistryKey` keys, matching the default container. `Register` must reject a duplicate key. `Find` must be safe to call while `Satisfy` is running.

## ⚠️ Errors and Cycles

Registration and resolution wrap sentinel errors. Check them with `errors.Is`.

A factory that needs its own output, directly or through other factories, fails with `ErrKeyLocked`. `Satisfy` then reports a cycle.

```go
if err := di.Factory(func(svc *ServiceA) *ServiceB {
    return &ServiceB{SvcA: svc}
}); err != nil {
    log.Fatal(err)
}

if err := di.Factory(func(svc *ServiceB) *ServiceA {
    return &ServiceA{SvcB: svc}
}); err != nil {
    log.Fatal(err)
}

target := struct {
    Svc *ServiceA
}{}

err := di.Satisfy(&target)
// errors.Is(err, dino.ErrKeyLocked)
```

When a factory returns an `error`, `Satisfy` preserves it. The same rule applies to a typed nil `error` and to an `error` returned by a function passed to `Satisfy`.

```go
func NewDatabase(cfg *Config) (*Database, error) {
    if cfg == nil {
        return nil, fmt.Errorf("config required")
    }

    return &Database{URL: cfg.DatabaseURL}, nil
}

if err := di.Factory(NewDatabase); err != nil {
    log.Fatal(err)
}

svc := &Service{}
if err := di.Satisfy(svc); err != nil {
    // err wraps the factory error
    log.Fatal(err)
}
```

## 📌 Behavior Notes

These rules are part of the container contract:

- Lookup uses exact type equality and an exact tag string.
- Only the `error` interface is treated as an error result. A concrete error type is a regular value.
- A typed nil stored in an `error` result is returned from `Satisfy`.
- One `Satisfy` runs at a time. A nested or concurrent `Satisfy` returns `ErrSatisfyLocked`.
- A factory registered under several tags runs once per tag and caches a separate instance for each tag.
- Embedded and nested structs are resolved as whole field types.
- Every exported zero field is resolved, including primitives, unless the field is non-zero or tagged `inject:"-"`.
- Package `github.com/yuppyweb/dino/helper` holds the reflect helpers used by the container.

## 📝 Examples

### Service Graph with Factories 🏗️

Factories wire the graph. `Satisfy` on the top-level value resolves the chain.

```go
package main

import (
    "fmt"
    "log"

    "github.com/yuppyweb/dino"
)

type Config struct {
    DatabaseURL string
}

type Database struct {
    URL string
}

type Logger struct{}

func (l *Logger) Info(msg string) {
    fmt.Println("[INFO]", msg)
}

type UserRepository struct {
    DB     *Database
    Logger *Logger
}

func (ur *UserRepository) GetUser(id string) string {
    ur.Logger.Info("Fetching user: " + id)
    return "User from " + ur.DB.URL
}

type UserService struct {
    Repo   *UserRepository
    Logger *Logger
}

func (us *UserService) FetchUser(id string) string {
    us.Logger.Info("UserService.FetchUser called")
    return us.Repo.GetUser(id)
}

type Handler struct {
    Service *UserService
    Logger  *Logger
}

func (h *Handler) HandleRequest(userID string) {
    h.Logger.Info("Handling request for user: " + userID)
    fmt.Println(h.Service.FetchUser(userID))
}

func main() {
    di, err := dino.New()
    if err != nil {
        log.Fatal(err)
    }

    if err := di.Provide(&Config{
        DatabaseURL: "postgres://localhost:5432/mydb",
    }); err != nil {
        log.Fatal(err)
    }

    if err := di.Provide(&Logger{}); err != nil {
        log.Fatal(err)
    }

    if err := di.Factory(func(cfg *Config) *Database {
        return &Database{URL: cfg.DatabaseURL}
    }); err != nil {
        log.Fatal(err)
    }

    if err := di.Factory(func(db *Database, logger *Logger) *UserRepository {
        return &UserRepository{DB: db, Logger: logger}
    }); err != nil {
        log.Fatal(err)
    }

    if err := di.Factory(func(repo *UserRepository, logger *Logger) *UserService {
        return &UserService{Repo: repo, Logger: logger}
    }); err != nil {
        log.Fatal(err)
    }

    handler := &Handler{}
    if err := di.Satisfy(handler); err != nil {
        log.Fatal(err)
    }

    handler.HandleRequest("user-123")
}
```

### Interface Factory 🔌

```go
type Logger interface {
    Info(msg string)
}

type ConsoleLogger struct{}

func (cl *ConsoleLogger) Info(msg string) {
    fmt.Println("[INFO]", msg)
}

type Service struct {
    Logger Logger
}

if err := di.Factory(func() Logger {
    return &ConsoleLogger{}
}); err != nil {
    log.Fatal(err)
}

if err := di.Factory(func(logger Logger) *Service {
    return &Service{Logger: logger}
}); err != nil {
    log.Fatal(err)
}

svc := struct {
    Svc *Service
}{}
if err := di.Satisfy(&svc); err != nil {
    log.Fatal(err)
}
```

## 🤝 Contributing

Contributions are welcome. Please open a pull request.

## 📄 License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
