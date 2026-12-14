# Pruebas de software

> **Corrección respecto a la versión anterior de este documento.** La versión entregada en la Actividad 4 listaba pruebas unitarias, de integración y de carga marcadas como "✅ PASS" que no existían en el repositorio, y el README reconocía que no había pruebas automatizadas. Esa tabla se retiró. Todo lo que aparece aquí corresponde a pruebas que están en el código y se pueden volver a ejecutar; la salida de la última ejecución está en [`evidencias/`](evidencias/).

## 1. Resumen de la última ejecución (13 de diciembre de 2026)

| Suite | Herramienta | Pruebas | Resultado | Cobertura |
|-------|-------------|---------|-----------|-----------|
| Backend: unitarias | `go test` | 25 (+24 subcasos) | 25/25 ✅ | ver abajo |
| Backend: integración (API + SQLite real) | `go test` + `httptest` | 10 | 10/10 ✅ | ver abajo |
| Frontend: unitarias e integración | Jest + React Testing Library | 22 | 22/22 ✅ | 87 % en `utils/` y `config/api.js` |
| **Total** | | **57** | **57/57 ✅** | Backend: **71,4 %** de sentencias |

Cobertura del backend medida con `-coverpkg=./...`. El total incluye `cmd/server/main.go` e `internal/config`, que no tienen pruebas porque solo arrancan el servidor. Los paquetes de dominio están entre el 74 % y el 87 %. Detalle por función en [`evidencias/backend-coverage.txt`](evidencias/backend-coverage.txt).

## 2. Cómo ejecutarlas

```bash
# Backend (desde backend/)
go test ./...                                   # todas
go test -v ./pkg/rest/api/                      # solo integración, detallado
go test -coverpkg=./... -coverprofile=c.out ./... && go tool cover -func=c.out

# Frontend (desde frontend/)
npm run test:ci                                 # todas, una vez
npm run test:coverage                           # con cobertura
```

El `Dockerfile` del backend ejecuta `go test ./...` antes de compilar: si una prueba falla, la imagen no se construye.

## 3. Estrategia

| Nivel | Qué se prueba | Cómo se aísla |
|-------|---------------|---------------|
| **Unitario: dominio** | Reglas de negocio de cada servicio y entidad (validaciones, propiedad, cálculo de cuotas, hash de contraseñas). | Cada `Repository` se reemplaza por un repositorio falso en memoria. Es posible porque los servicios dependen de interfaces (inversión de dependencias). |
| **Unitario: infraestructura** | Tokens JWT, almacenamiento de recibos, migración de la base. | Carpetas y bases temporales (`t.TempDir()`). |
| **Integración: API** | La API completa por HTTP: handlers, middleware, servicios, repositorios y SQLite real. | Cada prueba crea su propia base temporal y un servidor `httptest`. |
| **Unitario: frontend** | Cálculos del Dashboard, manejo del token, cierre de sesión ante 401. | Funciones puras; fechas fijas para no depender del día de ejecución. |
| **Integración: frontend** | Navegación Dashboard → Historial y rutas protegidas, renderizando las páginas reales. | La API se simula con `jest.mock`. |
| **Sistema (manual)** | Servidor real (`cmd/server`) recorrido con `curl`: health, registro, login, 401 sin token, crear deuda, pagar, ver saldo. | Base temporal. Ejecutada el 13/12/2026, todos los pasos con la respuesta esperada. |

### Técnicas de diseño de casos

- **Partición de equivalencia y valores límite:** montos 0, negativos y positivos; día de pago 1, 31 y 32; contraseña de 5 y 6 caracteres; saldo igual y mayor al total; día 31 en un mes de 30 días.
- **Pruebas negativas y de seguridad:** token vacío, alterado, expirado o firmado con otro secreto; acceso a datos de otro usuario; recibo `.exe`; nombres `../.env`.
- **Pruebas por tabla:** los casos inválidos se agrupan en tablas (`UT-07`, `UT-11`, `UT-16`, `UT-19`), con un subcaso por fila.

## 4. Casos de integración del backend

| ID | Escenario | Resultado esperado | Obtenido |
|----|-----------|--------------------|----------|
| IT-01 | `GET /health` | 200 | ✅ |
| IT-02 | Registro y login; registro duplicado; contraseña errónea; email inválido | 201 + token; 409; 401; 400 | ✅ |
| IT-03 | Rutas de finanzas sin token o con token falso | 401 en las 3 rutas, en ambos casos | ✅ |
| IT-04 | CRUD de ingresos; monto negativo | 201 / 200 / 200 / 200; 400 | ✅ |
| IT-05 | Pago con recibo: saldo 1.600.000 → 1.400.000, cuotas 8 → 7; recibo con token del dueño, sin token y de otro usuario | 200; 401; 404 | ✅ |
| IT-06 | Usuario B intenta listar, leer, borrar y pagar la deuda de A | Lista vacía; 404; 404; 404; el recibo del pago rechazado no queda en disco; la deuda de A sigue intacta | ✅ |
| IT-07 | Borrar un pago devuelve el saldo | Saldo vuelve a 1.600.000 | ✅ |
| IT-08 | Pago mayor al saldo; pagar una deuda saldada | Saldo 0 y `paid=true`; 409 | ✅ |
| IT-09 | Recibo `.exe` | 400 | ✅ |
| IT-10 | Cambio de contraseña: actual errónea; válido; login con la nueva; sin token | 401; 200; 200; 401 | ✅ |

El catálogo completo, con cada prueba unitaria y su relación con los requisitos, está en [REQUISITOS_Y_TRAZABILIDAD.md](REQUISITOS_Y_TRAZABILIDAD.md).

## 5. Pruebas de usabilidad

La prueba con usuarios en Maze, sus resultados y los cambios que provocó están en [REFINAMIENTOS.md](REFINAMIENTOS.md). La repetición de esa prueba sobre la versión refinada queda pendiente.

## 6. Defectos encontrados por las pruebas

Escribir las pruebas reveló defectos reales, que se corrigieron:

| Defecto | Prueba que lo detectó |
|---------|-----------------------|
| La API no arrancaba con bases de la primera versión: los índices sobre `user_id` se creaban antes de la migración que añade esa columna. | UT-23 (y la verificación con las bases existentes del repositorio) |
| Un pago rechazado dejaba el recibo guardado en disco. | IT-06 |
| "Días restantes" con día de pago 31 en noviembre daba una fecha de diciembre. | UT-F03 |
| "Gastos por Mes" acumulaba todas las cuotas en el mes actual. | UT-F05 |

## 7. Lo que no se probó

- **Carga y concurrencia:** no se hicieron pruebas de carga. SQLite admite un solo escritor a la vez (la conexión está limitada a 1); para muchos usuarios simultáneos habría que migrar a PostgreSQL.
- **Navegadores:** no hay pruebas end-to-end en navegador real (p. ej. Playwright); la interfaz se prueba con Jest y jsdom.
- **Imagen Docker:** el `Dockerfile` está preparado, pero no se construyó porque el equipo no tiene Docker instalado.
