# Decisiones

## 2026-12-05 — Los 400 y 404 de los servicios se reenvían a la UI

**Contexto:** los clientes HTTP devolvían un `fmt.Errorf` con el status como texto, y el error
handler respondía 500 a todo lo que no fuera un `fiber.Error`. Un pokémon inexistente llegaba a
la UI como 500 y no se podía distinguir de una caída.

**Decisión:**
- `httpclient.UpstreamError` es un tipo con `StatusCode`; `upstreamError` lo construye.
- `ErrorHandler` reenvía 400 y 404 del servicio con su mensaje (no `ue.Error()`, que incluye la
  URL interna). Cualquier otro status sigue siendo un 500 nuestro. Los 4xx se loguean como `Warn`.
- Primer test: `app_server_test.go`.

**Alternativas descartadas:**
- Reenviar cualquier 4xx: pokedex responde 409 a fallas internas, que para la UI no son un error
  de su request.
- Devolver 502 para los 5xx del servicio: más correcto, pero cambia lo que ve la UI hoy; queda
  para cuando se trabajen timeouts y reintentos en los clientes.

**Consecuencias:** un nuevo status con significado para la UI (p. ej. 409 por conflicto real) se
agrega en `relayedUpstreamStatuses`.
