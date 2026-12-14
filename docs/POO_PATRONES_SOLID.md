# Programación orientada a objetos en PayVue

## 1. Por qué Go y cómo aplica la POO

El backend está escrito en **Go**. Go no tiene la palabra `class` ni herencia, pero sí los mecanismos que definen la programación orientada a objetos:

| Concepto POO | Cómo se expresa en Go | Ejemplo en PayVue |
|--------------|------------------------|-------------------|
| **Clase / objeto** | `struct` con métodos (receptor) | `debt.Debt` con `Validate()`, `RemainingPayments()`, `OwnerID()` |
| **Encapsulamiento** | Identificadores en minúscula son privados al paquete | `type service struct { repo Repository }`: el campo `repo` no es accesible desde fuera; solo se crea con `debt.New(repo)` |
| **Abstracción** | `interface` | `debt.Service`, `debt.Repository`, `auth.TokenService`, `fileupload.Storage` |
| **Polimorfismo** | Una interfaz, varias implementaciones (satisfacción implícita) | `common.Owned` lo implementan `Income`, `Debt` y `Payment`; `debt.Repository` lo implementan el repositorio SQLite y el repositorio falso de las pruebas |
| **Herencia → composición** | Embebido de structs | `payment.PaymentWithDebt` embebe `Payment` y hereda sus campos y métodos (`HasReceipt()`) |
| **Constructor** | Función `New...` que devuelve la interfaz | `income.New(repo) income.Service`, `auth.NewJWTService(secret, ttl)` |

Se eligió Go porque el prototipo funcional de la Actividad 4 ya estaba construido en él, y porque su modelo de interfaces implícitas favorece justamente lo que pide la POO moderna: programar contra abstracciones y preferir composición sobre herencia.

### 1.1 Clase con estado y comportamiento: `Debt`

```go
// pkg/domain/debt/entities.go
type Debt struct {
	ID, UserID        int
	Name              string
	TotalAmount       float64
	RemainingAmount   float64
	InstallmentAmount float64
	PaymentDay        int
	Paid              bool
	// ...
}

func (d *Debt) OwnerID() int { return d.UserID }          // implementa common.Owned

func (d *Debt) Validate() error {                          // las reglas viven en la entidad
	switch {
	case strings.TrimSpace(d.Name) == "", d.TotalAmount <= 0,
		d.RemainingAmount < 0, d.RemainingAmount > d.TotalAmount,
		d.PaymentDay < 1 || d.PaymentDay > 31 /* ... */:
		return ErrInvalidDebtData
	}
	return nil
}

func (d *Debt) RemainingPayments() int {                   // comportamiento derivado del estado
	if d.InstallmentAmount <= 0 {
		return 0
	}
	return int(math.Ceil(d.RemainingAmount / d.InstallmentAmount))
}
```

### 1.2 Polimorfismo: una regla de autorización para tres tipos

```go
// pkg/domain/common/common.go
type Owned interface{ OwnerID() int }

func IsOwnedBy(entity Owned, userID int) bool {
	return userID > 0 && entity.OwnerID() == userID
}
```

`IsOwnedBy` recibe un `*Income`, un `*Debt` o un `*Payment` indistintamente. La regla "solo el dueño puede ver o modificar un registro" se escribe una vez y se aplica a todas las entidades.

### 1.3 Encapsulamiento y abstracción: los servicios

```go
// pkg/domain/income/service.go
type Service interface {                      // lo único que ve el resto del sistema
	CreateIncome(ctx context.Context, request CreateIncomeRequest) (*Income, error)
	GetIncome(ctx context.Context, userID, id int) (*Income, error)
	// ...
}

type service struct {                         // implementación privada
	repo Repository
	now  func() time.Time
}

func New(repo Repository) Service { return &service{repo: repo, now: time.Now} }
```

Los handlers HTTP dependen de `income.Service`, no de `*service`. No pueden saltarse las reglas de negocio ni acceder directamente al repositorio.

## 2. Patrones de diseño aplicados

| Patrón | Dónde | Para qué |
|--------|-------|----------|
| **Repository** | `pkg/domain/*/repository.go` (interfaz) + `pkg/repository/*` (SQLite) | Aislar el dominio de la base de datos. En las pruebas se sustituye por un repositorio en memoria. |
| **Inyección de dependencias / Composition Root** | `internal/container/container.go` | Crear todas las dependencias en un solo lugar y pasarlas por constructor. |
| **Middleware (Chain of Responsibility)** | `pkg/rest/api/middleware.go`, middlewares de chi | Cada petición pasa por RequestID → Logger → Recoverer → Timeout → CORS → autenticación antes del handler. |
| **DTO + Mapper** | `pkg/rest/entities` (entrada), `ToDebtResponse`/`ToIncomeResponse`/`ToPaymentResponse` (salida) | Separar el formato JSON de las entidades; nunca se expone `PasswordHash`. |
| **Strategy** | `auth.TokenService`, `fileupload.Storage` | Cambiar la estrategia (JWT por otra, disco local por almacenamiento en la nube) sin tocar los handlers. |
| **Unit of Work (transacción)** | `paymentRepo.CreatePayment` / `DeletePayment` | Registrar el pago y ajustar el saldo de la deuda de forma atómica. |

## 3. Principios SOLID

| Principio | Aplicación concreta |
|-----------|---------------------|
| **S**: responsabilidad única | El handler solo traduce HTTP; el servicio solo aplica reglas; el repositorio solo ejecuta SQL; `LocalStorage` solo maneja archivos. |
| **O**: abierto/cerrado | Para guardar recibos en la nube se crea otro tipo que implemente `fileupload.Storage`; ni el handler ni el servicio cambian. |
| **L**: sustitución de Liskov | Las pruebas reemplazan cada `Repository` por un `fakeRepo` en memoria y el servicio se comporta igual (ver `pkg/domain/*/service_test.go`). |
| **I**: segregación de interfaces | El servicio de pagos no depende de todo `debt.Repository`, solo de `payment.DebtFinder` (un método: `GetDebtByID`). |
| **D**: inversión de dependencias | Los servicios dependen de interfaces declaradas en el dominio (`Repository`); las implementaciones SQLite dependen del dominio, no al revés. |

## 4. Frontend

El frontend usa React con componentes de función y hooks, que es el estilo actual de React. La lógica que no es de interfaz se separó en módulos puros y probados:

- `utils/finance.js`: cálculos del Dashboard (ingresos del mes, días hasta el pago, pagos por mes).
- `config/api.js`: cliente HTTP con interceptores (añaden el token y cierran la sesión ante un 401).
