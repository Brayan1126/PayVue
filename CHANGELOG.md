# Changelog

Todos los cambios notables de este proyecto serán documentados en este archivo.

El formato está basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.0.0/),
y este proyecto adhiere a [Semantic Versioning](https://semver.org/lang/es/).

---
## [0.2.0] - 2026-12-13

Iteración de refinamiento a partir de la evaluación del prototipo (Maze) y de la retroalimentación de la Actividad 4. Detalle en `docs/REFINAMIENTOS.md`.

### Added
- Autenticación con token JWT (`Authorization: Bearer`), con expiración configurable (`TOKEN_TTL_HOURS`).
- Endpoint `POST /auth/change-password` y `GET /auth/me`.
- Verificación de propiedad: cada usuario solo puede ver y modificar sus propios ingresos, deudas, pagos y recibos.
- Eliminar un pago devuelve su monto al saldo de la deuda.
- 57 pruebas automatizadas (35 en Go, 22 en Jest) y evidencia de ejecución en `docs/evidencias/`.
- Dashboard: enlaces "Ver historial de ingresos →", "Ver deudas →" y "Ver pagos →".
- Historial: pestaña en la URL (`/history?tab=incomes|debts|payments`) y número de registros en cada pestaña.
- Documentación nueva en `docs/`: arquitectura, POO/patrones/SOLID, requisitos y trazabilidad, pruebas, refinamientos y despliegue.
- Wireframes de las 10 pantallas en `wireframes/`.

### Changed
- Historial abre en la pestaña **Ingresos** (antes Deudas), con el orden Ingresos, Deudas, Pagos.
- Dashboard: "Ingresos mensuales" cuenta solo el mes actual; "Gastos por Mes" pasa a "Pagos por Mes" con las fechas reales de los pagos; "Próximas a vencer" excluye deudas pagadas y se ordena por días restantes.
- Driver SQLite `mattn/go-sqlite3` reemplazado por `modernc.org/sqlite` (Go puro, sin gcc).
- Handlers HTTP reorganizados en `pkg/rest/api` como métodos de `Handler`; configuración y contenedor movidos a `internal/`.
- CORS restringido a los orígenes de `CORS_ALLOWED_ORIGINS`.
- Recibos: solo jpg, png, webp o pdf de hasta 10 MB, con nombre saneado y acceso solo para su dueño.

### Fixed
- La API aceptaba un `X-User-ID` enviado por el cliente y, sin él, devolvía los datos de todos los usuarios.
- "Cambiar contraseña" simulaba el guardado; "Recuperar contraseña" afirmaba haber enviado un correo.
- "Días restantes" fallaba con día de pago 31 en meses de 30 días.
- Bases de la primera versión no arrancaban (índices creados antes de migrar `user_id`).
- Un pago rechazado dejaba su recibo en disco.

### Removed
- Servicios heredados `cmd/reader`, `cmd/writer`, `cmd/app` y `pkg/rest/reader|writer`.
- Tabla de pruebas de `PRUEBAS_SOFTWARE.md` que reportaba pruebas inexistentes.
- Bases de datos `*.db` del control de versiones.

## [0.1.1] - 2025-10-21

### Added
- Configuración de backport

## [0.1.0] - 2025-10-21

### Added
- Configuración inicial del proyecto
- Estructura de directorios base

[0.1.0]: https://github.com/juanmgg04/payvue_proyecto_software/releases/tag/0.1.0
[0.1.1]: https://github.com/juanmgg04/payvue_proyecto_software/releases/tag/0.1.1

