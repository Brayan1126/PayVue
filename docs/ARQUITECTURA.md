# Arquitectura de PayVue

PayVue es una aplicación web de finanzas personales con dos piezas:

| Pieza | Tecnología | Carpeta |
|-------|------------|---------|
| API REST | Go 1.21+, router chi, SQLite (`modernc.org/sqlite`, Go puro) | `backend/` |
| Interfaz web | React 19, react-router 7, axios, Chart.js | `frontend/` |

## 1. Vista general

```
┌────────────────────┐  HTTPS/JSON + Authorization: Bearer <JWT>  ┌──────────────────────┐
│  Navegador (React) │ ─────────────────────────────────────────▶ │  API Go (:8080)      │
│  localhost:3000    │ ◀───────────────────────────────────────── │  cmd/server          │
└────────────────────┘                                            └──────────┬───────────┘
                                                                             │
                                                     ┌───────────────────────┼──────────────────┐
                                                     ▼                                          ▼
                                            SQLite  data/payvue.db                     uploads/ (recibos)
```

Es un único servicio (monolito por capas). La primera versión estaba dividida en un servicio de lectura y otro de escritura (puertos 8080/8081); se unificó porque ambos compartían la misma base SQLite y la separación no aportaba escalabilidad real. Ese código se eliminó del repositorio en la versión 0.2.0.

## 2. Capas del backend

Cada capa solo conoce a la de abajo, y siempre a través de **interfaces**:

```
 HTTP  ─▶  pkg/rest/api        Handler: traduce HTTP ⇄ casos de uso, valida JSON, autentica (middleware)
             │  usa interfaces user.Service, income.Service, debt.Service, payment.Service,
             │  auth.TokenService, fileupload.Storage
             ▼
           pkg/domain/*        Entidades + reglas de negocio + servicios (no saben nada de HTTP ni SQL)
             │  usa interfaces <módulo>.Repository
             ▼
           pkg/repository/*    Implementación SQLite de cada Repository
             ▼
           SQLite
```

`internal/container` es la **raíz de composición**: el único lugar donde se crean las implementaciones concretas y se conectan entre sí (inyección de dependencias manual).

### Estructura de carpetas

```
backend/
├── cmd/server/main.go           # Arranque: config → container → servidor HTTP → apagado ordenado
├── internal/
│   ├── config/                  # Variables de entorno / .env
│   └── container/               # Raíz de composición (crea y conecta dependencias)
└── pkg/
    ├── auth/                    # TokenService (JWT HS256)
    ├── domain/
    │   ├── common/              # Interfaz Owned, fechas
    │   ├── user/                # User, Service (registro, login, cambio de contraseña)
    │   ├── income/              # Income, Service
    │   ├── debt/                # Debt, Service
    │   └── payment/             # Payment, Service
    ├── repository/
    │   ├── database/            # Conexión, esquema y migraciones
    │   └── user/ income/ debt/ payment/   # Repositorios SQLite
    ├── rest/
    │   ├── api/                 # Handler, rutas, middleware de autenticación
    │   └── entities/            # DTOs de entrada con reglas de validación
    └── utils/fileupload/        # Storage de recibos (LocalStorage)
```

## 3. Flujo de una petición: registrar un pago

Corresponde al diagrama de secuencia de la Actividad 4, con los pasos de seguridad añadidos en esta versión.

1. El usuario envía el formulario (monto, deuda, fecha, recibo) desde **Agregar Pago**.
2. axios adjunta `Authorization: Bearer <token>` y hace `POST /finances/payment` (multipart).
3. `Handler.authenticate` valida el JWT y guarda el `userID` en el contexto de la petición. Sin token válido → **401**.
4. `Handler.createPayment` lee el formulario y guarda el recibo con `Storage.Save` (valida extensión y tamaño).
5. `payment.Service.CreatePayment`:
   - construye el `Payment` y ejecuta `payment.Validate()`;
   - busca la deuda (`DebtFinder.GetDebtByID`) y verifica con `common.IsOwnedBy` que sea del usuario → si no, **404**;
   - si la deuda ya está saldada → **409**.
6. `payment.Repository.CreatePayment` ejecuta en **una sola transacción**: `INSERT INTO payments` y `UPDATE debts SET remaining_amount = MAX(remaining_amount - monto, 0)`, marcando `paid = 1` si llega a 0.
7. Si el servicio rechazó el pago, el handler borra el recibo para no dejar archivos huérfanos.
8. Respuesta **201** con el pago; el frontend muestra la confirmación.

## 4. Seguridad

| Riesgo | Control | Dónde |
|--------|---------|-------|
| Suplantar a otro usuario | Token JWT firmado (HS256) con expiración; el `userID` sale del token, nunca del cliente | `pkg/auth`, `pkg/rest/api/middleware.go` |
| Leer o modificar datos ajenos | Cada servicio comprueba la propiedad (`common.IsOwnedBy`); si no es del usuario responde "no encontrado" | `pkg/domain/*/service.go` |
| Robo de contraseñas | bcrypt; el mismo error para email inexistente y contraseña errónea | `pkg/domain/user` |
| Subida de archivos maliciosos | Solo jpg/jpeg/png/webp/pdf, máx. 10 MB, nombre saneado | `pkg/utils/fileupload` |
| Path traversal en recibos | `Storage.Path` rechaza `..`, rutas y nombres vacíos; además se verifica que el recibo sea de un pago del usuario | `fileupload`, `payment.Service.CanAccessReceipt` |
| Inconsistencia de saldos | Pago + descuento (y borrado + restauración) en una transacción | `pkg/repository/payment` |
| CORS abierto | Lista de orígenes permitidos por configuración (`CORS_ALLOWED_ORIGINS`) | `internal/config` |

Limitación conocida: el token se guarda en `localStorage` del navegador. Es lo habitual en SPAs, pero queda expuesto si la página sufriera un XSS. La alternativa (cookie `HttpOnly`) queda en el backlog.

## 5. Modelo de datos

Igual al modelo de la Actividad 4, más la columna `user_id` en `incomes`, `debts` y `payments`, que asocia cada registro a su dueño (necesaria para el aislamiento de datos). Las bases creadas con la primera versión se migran automáticamente al arrancar.

```
users    (id PK, email UNIQUE, password_hash, created_at, updated_at)
incomes  (id PK, user_id, amount, source, date, created_at, updated_at)
debts    (id PK, user_id, name, total_amount, remaining_amount, due_date, interest_rate,
          num_installments, installment_amount, payment_day, paid, created_at, updated_at)
payments (id PK, user_id, amount, debt_id FK→debts ON DELETE CASCADE, receipt_filename,
          date, created_at, updated_at)
```

## 6. Frontend

```
src/
├── App.js                # Rutas; PrivateRoute exige token
├── config/api.js         # axios + interceptores (Bearer token, cierre de sesión ante 401)
├── config/mockApi.js     # Datos de ejemplo para el modo demo (REACT_APP_MOCK_API=true)
├── utils/finance.js      # Cálculos del Dashboard (funciones puras, probadas)
├── components/           # Sidebar, ProfilePanel, Toast
└── pages/                # Una página por ruta
```

Ver también: [POO, patrones y SOLID](POO_PATRONES_SOLID.md) · [Requisitos y trazabilidad](REQUISITOS_Y_TRAZABILIDAD.md) · [Pruebas](PRUEBAS_SOFTWARE.md) · [Refinamientos](REFINAMIENTOS.md) · [Despliegue](DESPLIEGUE.md)
