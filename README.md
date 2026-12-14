# PayVue

Aplicación web de finanzas personales: registra ingresos, deudas y pagos (con recibo adjunto) y muestra un Dashboard con el estado financiero del mes.

| Parte | Tecnología | Carpeta |
|-------|------------|---------|
| API REST | Go + chi + SQLite (Go puro) + JWT | [backend/](backend/) |
| Interfaz | React 19 + react-router 7 + Chart.js | [frontend/](frontend/) |
| Documentación | Arquitectura, POO, requisitos, pruebas, refinamientos | [docs/](docs/) |
| Wireframes | SVG importables en Figma | [wireframes/](wireframes/) |

```
┌──────────────┐  Authorization: Bearer <JWT>  ┌──────────────────┐     ┌──────────┐
│  Frontend    │ ────────────────────────────▶ │  API (Go, :8080) │ ──▶ │  SQLite  │
│  React :3000 │                               │  cmd/server      │     │ payvue.db│
└──────────────┘                               └────────┬─────────┘     └──────────┘
                                                        ▼
                                                 uploads/ (recibos)
```

## Inicio rápido

### Opción A: Docker

```bash
echo JWT_SECRET=un-secreto-largo > .env
docker compose up -d --build
```

Frontend en http://localhost:3000 · API en http://localhost:8080.

### Opción B: sin Docker

Requiere Go 1.21+ y Node 20+ (no hace falta gcc).

```bash
# Terminal 1: API
cd backend && go run ./cmd/server

# Terminal 2: frontend
cd frontend && npm install && npm start
```

### Opción C: solo el frontend, con datos de ejemplo

```bash
cd frontend
echo REACT_APP_MOCK_API=true > .env.local
npm install && npm start
```

Acepta cualquier email y contraseña. Útil para demos y capturas.

## Funcionalidades

- **Cuentas:** registro, inicio de sesión con token (JWT, 24 h por defecto) y cambio de contraseña.
- **Ingresos y deudas:** crear, listar, editar y eliminar. Cada deuda calcula sus cuotas restantes.
- **Pagos:** se abonan a una deuda, descuentan el saldo y aceptan un recibo (jpg, png, webp o pdf, máx. 10 MB). Al eliminar un pago, su monto vuelve a la deuda.
- **Dashboard:** ingresos del mes, cuotas del mes, ahorro, gráficas, deudas próximas a vencer y enlaces directos al historial.
- **Historial:** pestañas Ingresos, Deudas y Pagos con filtros. Se pueden abrir directamente con `/history?tab=incomes|debts|payments`.
- **Privacidad:** cada usuario solo ve y modifica sus propios datos y recibos.

## Pruebas

```bash
cd backend  && go test ./...        # 35 pruebas (unitarias + integración sobre SQLite real)
cd frontend && npm run test:ci      # 22 pruebas (Jest + Testing Library)
```

Resultados, cobertura y trazabilidad con los requisitos en [docs/PRUEBAS_SOFTWARE.md](docs/PRUEBAS_SOFTWARE.md) y [docs/REQUISITOS_Y_TRAZABILIDAD.md](docs/REQUISITOS_Y_TRAZABILIDAD.md).

## Pendiente

Ver el backlog en [docs/REFINAMIENTOS.md](docs/REFINAMIENTOS.md#4-backlog-comentarios-de-usuarios-que-no-se-implementaron-en-esta-iteración):
- recuperación de contraseña por correo (la pantalla existe, pero indica que aún no está disponible);
- categorías de ingresos por negocio;
- ahorros compartidos;
- rediseño visual;
- repetir la prueba de usabilidad sobre esta versión.

Cambios por versión en [CHANGELOG.md](CHANGELOG.md).
