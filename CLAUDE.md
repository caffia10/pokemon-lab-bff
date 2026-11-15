@~/dev/pokemon-lab-hub/ARCHITECTURE.md
@~/dev/pokemon-lab-hub/LEARNING_MODE.md

# bff (pokemon-lab-bff)

## Responsabilidad

**Backend for Frontend** de `poke-lab-ui`: compone y adapta datos de los servicios en el
formato que la UI necesita. No tiene base de datos ni reglas de negocio propias.

**No hace:** persistir nada ni contener lógica de dominio. Si algo requiere una regla de
negocio, esa regla va en el servicio dueño del dato. Marcar un Pokémon como inicial a
partir de una lista de ids es composición, así que sí está bien acá.

## Paradigma: Go concurrente, orientado a integración

- `internal/http/httpclient` — un cliente por servicio externo, sobre un `req_builder`
  común.
- `internal/application` — orquestadores (`RegionRetriever`): fan-out concurrente y
  armado de la respuesta.
- `internal/core` — modelos que la UI consume. Son contratos del BFF, no copias de los
  modelos de cada servicio.
- `internal/http` — rutas Fiber v3 y handlers.

Lo que se estudia acá:
- Concurrencia: `sync.WaitGroup.Go` (Go 1.25+) frente a `errgroup`, y **fallas parciales**
  (degradar la respuesta y loguear) frente a fallar todo. Hacer explícita esa elección en
  cada orquestador.
- `context.Context`: propagarlo a los clientes HTTP para cancelación y timeouts. Hoy
  `RegionRetriever.Do` recibe `ctx` pero no lo pasa a los clientes.
- Timeouts, reintentos y circuit breaking en los clientes.
- Escrituras concurrentes sobre `region`: cada goroutine escribe un campo distinto.
  Si se agregan más, revisar con `go test -race`.

## Comandos

```bash
go run ./cmd/main.go        # envs/local.env (launch.json ya las carga)
go build ./... && go vet ./...
go test -race ./...
```

## Endpoints

`POST|PUT|GET /api/pokemons` · `GET|DELETE /api/pokemons/:id`.
`RegionRetriever` existe pero todavía no tiene ruta registrada (`app_server.go`).
