# CLAUDE.md — keyforge-sdk

## Objetivo

Toolkit para devs que quieren escribir **plugins** o **clientes externos** del daemon KeyForge. Provee la **especificación del protocolo** en plano y **helpers convenientes** en cada lenguaje, sin obligar a usarlos (cualquier lenguaje con WebSocket + JSON puede hablar con KeyForge).

## Scope

- Documentación completa del protocolo WebSocket: handshake, mensajes, eventos del lifecycle de plugins.
- Helpers en Go (`go/`), Node (`node/`, paquete npm `@jdg-keyforge/sdk`) y Python (`python/`, paquete PyPI `jdg-keyforge-sdk`), con la misma semántica.
- Manifiesto de plugin (`manifest.json`) — formato y validador.

**Fuera de scope:**

- No implementa el server (eso es `keyforge-core`).
- No define los schemas de mensajes (eso es `keyforge-protocol`).

## Stack

- **Go** (`go/`): Go 1.27 (CI compila con la última estable, `go-version: stable`, para que govulncheck vea la stdlib parcheada). WebSocket con `github.com/coder/websocket` (misma lib que `keyforge-core`; `websocket.Accept` sirve para el server fake de los tests). Tests: `testify`, `mockery`.
- **Node** (`node/`, paquete npm `@jdg-keyforge/sdk`): Node ≥22.4, TS estricto, **sin dependencias en runtime** (WebSocket nativo; `ws` solo como devDep para el daemon falso de los tests, `src/testing.ts`, fuera del build y del coverage).
  - Los examples de `examples/node/*` dependen de `file:../../../node`: necesitan `npm run build` en `node/` antes.
  - Los miembros `@internal` (`runWithEnv`, `Conn.send`/`nextFrame`) quedan fuera del `.d.ts` por `stripInternal`.
  - Tests: Vitest con coverage v8 (umbral 95% en líneas, statements, funciones y branches). Lint: ESLint (typescript-eslint strict + stylistic) + Prettier, mismo config que `keyforge-desktop`; los examples comparten el de `node/` vía `npm run lint:examples`.
- **Python** (`python/`, paquete PyPI `jdg-keyforge-sdk`): siempre la **última** versión de Python (hoy 3.15, en `.python-version` y `requires-python`; regla del owner para todo KeyForge). Tooling con **uv**. Única dependencia en runtime: `websockets`.
  - Tests: pytest + pytest-asyncio (`asyncio_mode = auto`) + pytest-cov (`fail_under = 95`). Lint: ruff (lint + format) y mypy `--strict` con `disallow_any_explicit`. Los examples comparten el config de ruff vía `extend`.
- **Tipos del protocolo:** nunca se redefinen a mano. Go: módulo `github.com/JoniDG/keyforge-protocol/go` (tag `go/vX.Y.Z`; en `go get` va sin el prefijo: `@v0.16.1`). Node: `@jdg-keyforge/protocol`. Python: `jdg-keyforge-protocol`.
- **Lint Go:** `golangci-lint`, siempre la **última release** (decisión del owner): CI usa `version: latest` y `make lint` compara la instalada con la última de GitHub (sin red avisa y corre igual). Los examples no tienen Makefile ni `.golangci.yml` propios: comparten `go/.golangci.yml`, local vía `make lint-examples` y en CI vía `--config`. Un salto de versión mayor (v3) puede romper CI hasta migrar `.golangci.yml` y, probablemente, subir también `golangci-lint-action`.
- **Seguridad en CI:** gitleaks (job `secrets`), `govulncheck` en los jobs Go, `npm audit --audit-level=high` y `pip-audit` (sobre `uv export --frozen --all-groups`) en los de Node y Python, y CodeQL (`codeql.yml`, repo público). Corren también semanalmente y por `workflow_dispatch`. Dependabot (`.github/dependabot.yml`) cubre `gomod`, `npm`, `uv` y `github-actions`. Actions de terceros pineadas por SHA.
- **Publish:** lo corre el owner. npm con tag `node/vX.Y.Z`; PyPI (`uv build && uv publish`) con tag `python/vX.Y.Z`.

## Dónde está el detalle (regla dura)

Este archivo tiene solo lo transversal. **Las decisiones y el porqué de cada subsistema viven en el comentario del módulo que lo implementa**, en inglés (regla de idioma del código):

- Go: el `doc.go` del paquete (o el comentario `// Command` de un example).
- TS (`node/`): el comentario de cabecera (`@module`) del archivo principal del módulo.
- Python (`python/`): el docstring del módulo.

Antes de tocar un módulo, leé ese comentario. Una decisión nueva se documenta ahí en el mismo PR; acá solo se agrega si cambia una regla que cruza módulos o lenguajes. Si el PR agrega un subsistema, suma su fila a la tabla. Esos comentarios son **públicos** (repo, pkg.go.dev, `help()` de Python): se escriben para un dev externo, sin nomenclatura de planning interno.

| Tema                                                                                                                            | Dónde                               |
| ------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| Conexión Go: hello, token fuera de los errores, límite de 32 KiB, cancelar un `ReadEvent` bloqueado corta sin close frame       | `go/client/doc.go`                  |
| Runtime de plugins Go: dispatch secuencial, lector + cola de 128, cola llena → drop, panics recuperados, cierre y no reconexión | `go/plugin/doc.go`                  |
| Conexión Node: WebSocket nativo, guards a mano, 32 KiB → 4009, `close()` con 5 s y `process.exit`, `AbortSignal`                | `node/src/client.ts`                |
| Runtime de plugins Node: espejo de Go, abort de `run`                                                                           | `node/src/plugin.ts`                |
| Conexión Python: opciones de `connect`, reconstrucción de `TypedDict` sin `cast`, URL redactada en errores de `dial`            | `python/src/keyforge_sdk/client.py` |
| Runtime de plugins Python: cancelación de tasks, `task.cancelling()`, logging (`text_logger`, `LogfmtFormatter`)                | `python/src/keyforge_sdk/plugin.py` |
| Distribución de plugins Python (`vendor/`, entrypoint por SO)                                                                   | `examples/python/counter/main.py`   |
| Credenciales de un plugin (subcomando `login`, `plugin-data/<id>/`, OAuth PKCE)                                                 | `examples/go/spotify/main.go`       |

## Comandos

Para el SDK Go:

```bash
cd go
make test
make lint           # falla si la instalada no es la última release (la que usa CI)
make lint-examples  # lintea examples/go/* con go/.golangci.yml
make lint-install   # instala la última release de golangci-lint en $(go env GOPATH)/bin
```

## Reglas duras

### Identidad del owner

- 👤 **Identidad del owner:**
  - LICENSE / copyright / contacto público: **Jonathan Daniel Gomez** / `jonathan.d.gomez98@gmail.com`
  - Commits / GitHub: **JoniDG** / `jonathan.d.gomez98+github@gmail.com`
- 🚨 **Antes de cada commit y push:** verificar `git config user.name` = `JoniDG` y `git config user.email` = `jonathan.d.gomez98+github@gmail.com`.

### API estable

- Cualquier cambio en la API pública del SDK Go es **breaking** y requiere bump de major version.
- Documentar cada función exportada con godoc.
- `go/`, `node/` y `python/` mantienen la **misma semántica** para que un tutorial funcione cross-stack.

### Tipado

- Go: `interface{}` y `any` prohibidos.
- TS: `strict: true`, no `any`.
- Python: `mypy --strict` + `disallow_any_explicit`, no `Any`.

### Tests (Go)

- Coverage mínimo 95%.
- Tests del client deben usar un WS server fake (no levantar el daemon real).
- Los ejemplos de `examples/go/` llevan test (manifest válido contra `protocol.PluginManifest`, cada action con su handler) y corren en el job `examples-go` del CI.

### Plugins externos primero

- Diseñá la API pensando en un dev externo escribiendo su primer plugin en una tarde.
- Si una API requiere conocer internals de KeyForge, está mal diseñada.

## Para Claude — cómo ayudarme acá

- Para cualquier cambio en el helper de WebSocket, consultar Context7 sobre la lib elegida.
- Cada feature nueva del SDK requiere ejemplo en `examples/` que la demuestre.
- `docs/tutorial-go.md` construye paso a paso `examples/go/counter`: si cambia uno, se actualiza el otro en el mismo PR (los fragmentos finales del tutorial, incluidos los tests del paso 7, son copia textual del ejemplo, que CI testea; los de pasos intermedios son versiones previas del mismo código).
- Antes de agregar un lenguaje nuevo: revisar el SDK Go y replicar la misma forma. Consistencia > novedad por lenguaje.

## Referencias

- Contexto cross-repo: [`../CLAUDE.md`](../CLAUDE.md)
- Spec del protocolo: [`docs/`](./docs/) (en este repo)
- Schemas: `../keyforge-protocol/`
