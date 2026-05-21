# coco-lift

Framework layer sitting between `coco-server` and application code:

- **`resource/`** — generic REST resource runtime (GET, POST, PATCH,
  PUT, DELETE, collection listing) with typed event listeners.
- **`routes/`** — merges per-domain `route*.yaml` files from a host's
  `fs.FS` and expands `ApiResourceHandler` shorthand entries.
- **`security/`** — scope-based authorisation layer that plugs into
  `coco-server/server/routing`.

Imported as `github.com/a-digi/coco-lift`.

## Integration

The host app reads its own config + provides its embedded FS:

```go
import (
    liftRoutes "github.com/a-digi/coco-lift/routes"
    liftSecurity "github.com/a-digi/coco-lift/security"
)

yamlBytes, _ := liftRoutes.LoadRoutesYAML(myEmbedFS)
authCfgBytes, _ := os.ReadFile("config.json")

secLayer := liftSecurity.NewScopeSecurityLayer(handlerMap, authCfgBytes, yamlBytes)
```

The library itself reaches for no filesystem, no global state, no
environment variables — everything comes in at construction time.
