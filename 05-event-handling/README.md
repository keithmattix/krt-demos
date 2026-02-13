# Event Handling — `Register` / `RegisterBatch`

## What is it?

`Register` and `RegisterBatch` are how you **subscribe** to changes in a krt Collection. They are the **system boundaries** — the point where krt's reactive pipeline connects to the outside world (XDS pushes, status writers, logging, metrics, etc.).

```go
// Register subscribes to individual events.
Register(f func(o Event[T])) HandlerRegistration

// RegisterBatch subscribes to batches of events for efficiency.
// runExistingState: if true, the handler is called with all current objects on registration.
RegisterBatch(f func(o []Event[T]), runExistingState bool) HandlerRegistration
```

Each `Event[T]` contains:
- `Old *T` — the previous object (set on Update and Delete)
- `New *T` — the new object (set on Add and Update)
- `Event controllers.EventType` — the change type (Add, Update, Delete)

Helper methods on `Event[T]`:
- `Items() []T` — returns both Old and New if present
- `Latest() T` — returns New for add/update, Old for delete

Key semantics:
- Each handler gets its own **unbounded event queue** — slow handlers won't block others
- Events are delivered **in order** and are never dropped or deduplicated
- Events are only fired when the object actually **changes** (equality-checked)

## Why use it?

Inside krt, dependencies are wired automatically via `Fetch`. But at the **edges** of your system, you need `Register`/`RegisterBatch` to push changes into non-krt systems. Common patterns:
- **Push to XDS**: When configs change, trigger an XDS push to Envoy proxies
- **Update status**: When a derived status changes, write it back to the Kubernetes API
- **Logging/metrics**: Observe what's changing in the system
- **External notifications**: Push changes to webhooks, queues, etc.

## Demo

This demo creates a pipeline of collections and registers event handlers at the boundary to simulate pushing updates to an "XDS server" and a "status writer."

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/config/kube/gateway/controller.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/gateway/controller.go)

In Istio's Gateway API controller, `RegisterBatch` is used at the system boundary to push config updates to the XDS server whenever VirtualServices or DestinationRules change:

```go
outputs.VirtualServices.RegisterBatch(pushXds(xdsUpdater,
    func(t config.Config) model.ConfigKey {
        return model.ConfigKey{
            Kind:      kind.VirtualService,
            Name:      t.Name,
            Namespace: t.Namespace,
        }
    }), false)
```

The `pushXds` helper collects all changed config keys from the event batch and triggers a single XDS push:

```go
func pushXds[T any](xds model.XDSUpdater, f func(T) model.ConfigKey) func(events []krt.Event[T]) {
    return func(events []krt.Event[T]) {
        cu := sets.New[model.ConfigKey]()
        for _, e := range events {
            for _, i := range e.Items() {
                c := f(i)
                if c != (model.ConfigKey{}) {
                    cu.Insert(c)
                }
            }
        }
        xds.ConfigUpdate(&model.PushRequest{
            Full:           true,
            ConfigsUpdated: cu,
            Reason:         model.NewReasonStats(model.ConfigUpdate),
        })
    }
}
```

This pattern — `RegisterBatch` with `runExistingState=false` — is how krt connects its internal reactive graph to Istio's XDS push mechanism.
