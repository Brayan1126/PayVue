# PayVue Backend

API REST en Go. Autentica con JWT y guarda los datos en SQLite.

- **Router:** [chi v5](https://github.com/go-chi/chi)
- **Base de datos:** SQLite con [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), escrito en Go puro (no requiere gcc)
- **Autenticación:** JWT HS256 ([golang-jwt/jwt v5](https://github.com/golang-jwt/jwt)); contraseñas con bcrypt
- **Validación:** go-playground/validator más las reglas de negocio de cada entidad

Diseño y justificación en [docs/ARQUITECTURA.md](../docs/ARQUITECTURA.md) y [docs/POO_PATRONES_SOLID.md](../docs/POO_PATRONES_SOLID.md).

## Ejecutar

```bash
cd backend
cp env.example .env       # opcional; cambia JWT_SECRET
go run ./cmd/server       # o: make run
curl http://localhost:8080/health   # → OK - PayVue API Server
```

Al arrancar se crean la carpeta y las tablas de la base de datos, y se migran las bases de la primera versión.

| Comando | Qué hace |
|---------|----------|
| `make run` | Ejecuta la API |
| `make test` | Todas las pruebas |
| `make cover` | Pruebas con reporte de cobertura |
| `make build` | Binario en `bin/` |

Variables de entorno: ver [env.example](env.example) y [docs/DESPLIEGUE.md](../docs/DESPLIEGUE.md).

## API

Base URL: `http://localhost:8080`. Todas las rutas `/finances/*` y `/auth/me` y `/auth/change-password` requieren el header:

```
Authorization: Bearer <token>
```

El token se obtiene en `/auth/login` y dura 24 horas (`TOKEN_TTL_HOURS`). Sin token válido → **401**. Un registro de otro usuario responde **404**, como si no existiera.

| Método | Ruta | Auth | Descripción |
|--------|------|:----:|-------------|
| GET | `/health` | | Health check |
| POST | `/auth/register` | | Crear cuenta |
| POST | `/auth/login` | | Iniciar sesión → `token` |
| POST | `/auth/logout` | | Solo devuelve un mensaje; el cliente descarta el token |
| GET | `/auth/me` | ✔ | Usuario del token |
| POST | `/auth/change-password` | ✔ | Cambiar contraseña |
| GET · POST | `/finances/income` | ✔ | Listar · crear ingresos |
| GET · PUT · DELETE | `/finances/income/{id}` | ✔ | Ver · editar · eliminar |
| GET · POST | `/finances/debt` | ✔ | Listar · crear deudas |
| GET · PUT · DELETE | `/finances/debt/{id}` | ✔ | Ver · editar · eliminar |
| GET · POST | `/finances/payment` | ✔ | Listar · registrar pago (multipart) |
| DELETE | `/finances/payment/{id}` | ✔ | Eliminar pago (el monto vuelve a la deuda) |
| GET | `/finances/payment/receipt/{archivo}` | ✔* | Descargar recibo propio |

\* Acepta además `?token=<token>`, porque los recibos se muestran en `<img>` o se abren en una pestaña nueva, donde el navegador no envía headers.

Las listas se devuelven como array JSON. Los errores tienen la forma `{"error": "codigo", "message": "texto para el usuario"}`.

| Código | Cuándo |
|--------|--------|
| 400 | JSON inválido o datos que no cumplen las reglas |
| 401 | Falta el token, es inválido o expiró; credenciales incorrectas |
| 404 | No existe o pertenece a otro usuario |
| 409 | Email ya registrado; pago a una deuda ya saldada |

### Ejemplos

```bash
# Registro y login
curl -X POST localhost:8080/auth/register -H "Content-Type: application/json" \
  -d '{"email":"ana@mail.com","password":"secreto123"}'
TOKEN=$(curl -s -X POST localhost:8080/auth/login -H "Content-Type: application/json" \
  -d '{"email":"ana@mail.com","password":"secreto123"}' | jq -r .token)

# Crear deuda
curl -X POST localhost:8080/finances/debt -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{
    "name": "Tarjeta Visa", "total_amount": 2400000, "remaining_amount": 1600000,
    "due_date": "2027-05-15", "interest_rate": 2.1, "num_installments": 12,
    "installment_amount": 200000, "payment_day": 15 }'

# Registrar pago con recibo (campos: amount, debt_id, date opcional, receipt opcional)
curl -X POST localhost:8080/finances/payment -H "Authorization: Bearer $TOKEN" \
  -F amount=200000 -F debt_id=1 -F date=2026-12-13 -F receipt=@recibo.pdf
```

### Reglas de negocio

- **Usuario:** email válido y único (no distingue mayúsculas); contraseña de 6 o más caracteres.
- **Ingreso:** `amount` > 0; `source` no vacío; `date` en formato AAAA-MM-DD.
- **Deuda:** `name` no vacío; `total_amount` > 0; 0 ≤ `remaining_amount` ≤ `total_amount`; `num_installments` > 0; `installment_amount` > 0; `payment_day` entre 1 y 31; `interest_rate` ≥ 0; `due_date` en formato AAAA-MM-DD. Si el saldo es 0, queda `paid`. `remaining_payments` = ⌈saldo / cuota⌉.
- **Pago:** `amount` > 0; la deuda debe ser del usuario y no estar saldada. El saldo baja sin pasar de 0, en la misma transacción que el pago.

## Estructura

```
cmd/server/          Punto de entrada
internal/config/     Configuración (.env / variables de entorno)
internal/container/  Raíz de composición: crea y conecta dependencias
pkg/auth/            TokenService (JWT)
pkg/domain/          Entidades, reglas y servicios: user, income, debt, payment, common
pkg/repository/      Implementación SQLite de cada repositorio + esquema/migraciones
pkg/rest/api/        Handler HTTP, rutas, middleware de autenticación
pkg/rest/entities/   DTOs de entrada con validación
pkg/utils/fileupload Almacenamiento de recibos
```

## Pruebas

```bash
go test ./...                                     # 35 pruebas
go test -coverpkg=./... -coverprofile=c.out ./... # cobertura total (71 %)
```

- Las pruebas unitarias (`pkg/domain/*/service_test.go` y otras) usan repositorios falsos en memoria.
- Las de integración (`pkg/rest/api/api_test.go`) levantan la API con una SQLite temporal y la recorren por HTTP.

Detalle en [docs/PRUEBAS_SOFTWARE.md](../docs/PRUEBAS_SOFTWARE.md).
