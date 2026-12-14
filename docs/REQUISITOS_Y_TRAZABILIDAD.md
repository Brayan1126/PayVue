# Requisitos, historias de usuario y trazabilidad

Este documento relaciona cada requisito con la historia de usuario que lo concreta y con las pruebas automatizadas que lo verifican. Los requisitos parten de los casos de uso de la Actividad 4 (Autenticarse, Gestionar deudas, Registrar pago, Adjuntar recibo, Gestionar ingresos y Ver estado financiero) y de los hallazgos de la prueba de usabilidad ([REFINAMIENTOS.md](REFINAMIENTOS.md)).

Resultados de la última ejecución, del 13 de diciembre de 2026: **57 pruebas automatizadas, 57 aprobadas** (35 del backend y 22 del frontend). La salida completa está en [`evidencias/`](evidencias/).

## 1. Requisitos funcionales

| ID | Requisito | Caso de uso (Act. 4) |
|----|-----------|----------------------|
| RF-01 | Registrar una cuenta con email único y contraseña de al menos 6 caracteres. | Autenticarse |
| RF-02 | Iniciar sesión y recibir un token de sesión con expiración. | Autenticarse |
| RF-03 | Cambiar la contraseña, confirmando la contraseña actual. | Autenticarse |
| RF-04 | Registrar, consultar, editar y eliminar ingresos (monto, fuente, fecha). | Gestionar ingresos |
| RF-05 | Registrar, consultar, editar y eliminar deudas (total, saldo, cuota, n.º de cuotas, día de pago, fecha límite, interés) y calcular cuotas restantes. | Gestionar deudas |
| RF-06 | Registrar un pago a una deuda; el saldo se descuenta y la deuda queda pagada al llegar a 0. | Registrar pago |
| RF-07 | Adjuntar un recibo al pago (jpg, png, webp o pdf, máx. 10 MB) y consultarlo después. | Adjuntar recibo |
| RF-08 | Eliminar un pago devuelve su monto al saldo de la deuda. | Registrar pago |
| RF-09 | Ver el estado financiero: ingresos del mes, cuotas del mes, ahorro, historial de ingresos, deudas restantes, próximas a vencer y pagos por mes. | Ver estado financiero |
| RF-10 | Consultar un historial filtrable de ingresos, deudas y pagos. | Ver estado financiero |

## 2. Requisitos no funcionales

| ID | Requisito | Criterio medible |
|----|-----------|------------------|
| RNF-01 | **Seguridad, autenticación:** toda operación sobre finanzas exige un token válido. | Sin token, o con un token alterado o expirado, la API responde 401. |
| RNF-02 | **Seguridad, aislamiento:** un usuario no puede ver ni modificar datos de otro. | Leer, editar, borrar o pagar un registro ajeno responde 404, y el registro no cambia. |
| RNF-03 | **Seguridad, credenciales:** las contraseñas se guardan con hash y los errores no revelan qué cuentas existen. | bcrypt; mismo error para email inexistente y contraseña errónea. |
| RNF-04 | **Integridad:** pago y ajuste de saldo son atómicos. | Transacción única; el saldo nunca queda negativo ni supera el total. |
| RNF-05 | **Usabilidad:** el historial de ingresos es alcanzable en 1 clic desde el Dashboard. | Antes 2 clics (Historial → pestaña Ingresos); ahora 1. |
| RNF-06 | **Portabilidad:** se construye sin compilador de C y se despliega con Docker. | `CGO_ENABLED=0`; `docker compose up` levanta API y frontend. |
| RNF-07 | **Mantenibilidad:** arquitectura por capas desacoplada por interfaces, con pruebas automatizadas. | `go test ./...` y `npm run test:ci` pasan; la imagen Docker no se construye si fallan las pruebas. |

## 3. Historias de usuario y criterios de aceptación

**HU-01: Crear cuenta** (RF-01, RNF-03)
*Como* persona que quiere ordenar sus finanzas, *quiero* registrarme con mi correo *para* tener mis datos privados.
- Dado un correo nuevo y una contraseña de 6 o más caracteres, cuando me registro, entonces la cuenta se crea y la contraseña no se guarda en texto plano.
- Dado un correo ya registrado (sin importar mayúsculas), cuando intento registrarlo, entonces recibo "El correo ya está registrado" (409).
- Dada una contraseña de menos de 6 caracteres, entonces el registro se rechaza (400).

**HU-02: Iniciar sesión** (RF-02, RNF-01, RNF-03)
*Como* usuario registrado, *quiero* iniciar sesión *para* acceder solo a mis finanzas.
- Dadas credenciales válidas, cuando inicio sesión, entonces recibo un token y entro al Dashboard.
- Dado un correo inexistente o una contraseña errónea, entonces veo el mismo mensaje "Correo o contraseña incorrectos" (401).
- Dado que mi token expiró, cuando hago cualquier acción, entonces la app me devuelve al login.

**HU-03: Cambiar contraseña** (RF-03)
*Como* usuario, *quiero* cambiar mi contraseña *para* mantener segura mi cuenta.
- Si la contraseña actual es incorrecta, el cambio se rechaza (401).
- Tras un cambio válido, la contraseña anterior deja de funcionar y la nueva sí.

**HU-04: Gestionar ingresos** (RF-04, RNF-02)
*Como* usuario, *quiero* registrar mis ingresos *para* saber cuánto dinero entra cada mes.
- Monto mayor que 0, fuente no vacía y fecha AAAA-MM-DD; si no se cumple, se rechaza (400).
- Puedo editar y eliminar mis ingresos; los de otra persona no existen para mí (404).

**HU-05: Gestionar deudas** (RF-05, RNF-02)
*Como* usuario, *quiero* registrar mis deudas *para* saber cuánto debo y cuántas cuotas me faltan.
- El saldo no puede superar el total; el día de pago está entre 1 y 31; la cuota es mayor que 0.
- Las cuotas restantes se redondean hacia arriba (1.100 / 200 = 6 cuotas).
- Una deuda con saldo 0 queda marcada como pagada.

**HU-06: Registrar pago con recibo** (RF-06, RF-07, RNF-02, RNF-04)
*Como* usuario, *quiero* registrar un pago y adjuntar su recibo *para* llevar el control y tener el soporte.
- Al pagar, el saldo de la deuda baja en el monto pagado y nunca queda por debajo de 0.
- Si el saldo llega a 0, la deuda queda pagada y no admite más pagos (409).
- Solo se aceptan recibos jpg, png, webp o pdf de hasta 10 MB.
- Solo yo puedo ver mis recibos; nadie puede pagar ni consultar mis deudas.

**HU-07: Corregir un pago** (RF-08, RNF-04)
*Como* usuario, *quiero* eliminar un pago registrado por error *para* que el saldo vuelva a ser correcto.
- Al eliminar el pago, su monto vuelve al saldo de la deuda (sin superar el total).

**HU-08: Ver mi estado financiero** (RF-09)
*Como* usuario, *quiero* un resumen al entrar *para* entender mi situación de un vistazo.
- "Ingresos mensuales" suma solo los ingresos del mes actual.
- "Cuotas del mes" suma las cuotas de las deudas pendientes; "Ahorro" es la diferencia.
- "Próximas a vencer" muestra las deudas pendientes ordenadas por días restantes (un día 31 en un mes de 30 días se toma como el último día del mes).

**HU-09: Encontrar mi historial de ingresos** (RF-10, RNF-05). *Nueva, a partir de la prueba en Maze.*
*Como* usuario en el Dashboard, *quiero* llegar directamente a mi historial de ingresos *para* no perderme en el menú.
- La tarjeta "Historial de Ingresos" del Dashboard tiene el enlace "Ver historial de ingresos →".
- Al abrir Historial, la primera pestaña (y la seleccionada por defecto) es Ingresos.
- La URL `/history?tab=incomes|debts|payments` abre la pestaña indicada.

## 4. Matriz de trazabilidad

UT = prueba unitaria, IT = prueba de integración, F = frontend. Los nombres coinciden con las funciones de prueba del código (p. ej. `TestUT13_...`).

| Requisito | HU | Pruebas que lo verifican | Resultado |
|-----------|----|--------------------------|-----------|
| RF-01 | HU-01 | UT-01, UT-02, UT-03, IT-02 | ✅ PASS |
| RF-02 | HU-02 | UT-04, UT-05, UT-18, IT-02, UT-F06 | ✅ PASS |
| RF-03 | HU-03 | UT-25, IT-10 | ✅ PASS |
| RF-04 | HU-04 | UT-06, UT-07, UT-09, IT-04 | ✅ PASS |
| RF-05 | HU-05 | UT-10, UT-11, UT-12, UT-14, UT-F04 | ✅ PASS |
| RF-06 | HU-06 | UT-15, UT-16, IT-05, IT-08 | ✅ PASS |
| RF-07 | HU-06 | UT-20, UT-21, IT-05, IT-09, UT-F06 | ✅ PASS |
| RF-08 | HU-07 | UT-17, IT-07 | ✅ PASS |
| RF-09 | HU-08 | UT-F01, UT-F02, UT-F03, UT-F05 | ✅ PASS |
| RF-10 | HU-09 | UT-F08, IT-F01 | ✅ PASS |
| RNF-01 | HU-02 | UT-19, IT-03, UT-F07, IT-F02 | ✅ PASS |
| RNF-02 | HU-04/05/06 | UT-08, UT-13, UT-16, UT-17, IT-05, IT-06 | ✅ PASS |
| RNF-03 | HU-01/02 | UT-01, UT-05 | ✅ PASS |
| RNF-04 | HU-06/07 | IT-05, IT-07, IT-08 | ✅ PASS |
| RNF-05 | HU-09 | IT-F01 (verifica el enlace y la pestaña por defecto) | ✅ PASS |
| RNF-06 | — | UT-23, UT-24 (BD nueva y migración sin gcc); build Docker | ✅ PASS (Docker: pendiente de ejecutar, ver nota) |
| RNF-07 | — | Toda la suite | ✅ PASS |

**Nota sobre RNF-06:** el `Dockerfile` ejecuta las pruebas antes de compilar, pero la imagen no se construyó en esta iteración porque el equipo de desarrollo no tiene Docker instalado. La compilación sin CGO sí se verificó localmente.

**Nota sobre RNF-05:** la prueba automatizada verifica que el camino de 1 clic exista. Falta confirmar que reduce los abandonos repitiendo la prueba en Maze con usuarios, ver [REFINAMIENTOS.md](REFINAMIENTOS.md#5-validación-pendiente).

## 5. Catálogo de pruebas

| ID | Prueba (función) | Archivo |
|----|------------------|---------|
| UT-01 | Registro guarda hash y normaliza email | `backend/pkg/domain/user/service_test.go` |
| UT-02 | Registro rechaza email duplicado | ídem |
| UT-03 | Registro rechaza contraseña corta | ídem |
| UT-04 | Login con credenciales válidas | ídem |
| UT-05 | Login: mismo error para contraseña errónea o email inexistente | ídem |
| UT-25 | Cambio de contraseña exige la actual | ídem |
| UT-06 | Crear ingreso válido | `backend/pkg/domain/income/service_test.go` |
| UT-07 | Ingreso inválido (monto ≤ 0, fuente vacía, fecha errónea o inexistente) | ídem |
| UT-08 | Otro usuario no puede leer, editar ni borrar un ingreso | ídem |
| UT-09 | El dueño edita y borra su ingreso | ídem |
| UT-10 | Crear deuda válida | `backend/pkg/domain/debt/service_test.go` |
| UT-11 | Deuda inválida (7 casos) | ídem |
| UT-12 | Cuotas restantes redondean hacia arriba | ídem |
| UT-13 | Otro usuario no accede a la deuda | ídem |
| UT-14 | Saldo 0 marca la deuda como pagada | ídem |
| UT-15 | Pago sobre deuda propia | `backend/pkg/domain/payment/service_test.go` |
| UT-16 | Pago rechazado (monto 0, fecha errónea, deuda inexistente, ajena o saldada) | ídem |
| UT-17 | Solo el dueño borra el pago y ve el recibo | ídem |
| UT-18 | Generar y validar token | `backend/pkg/auth/token_test.go` |
| UT-19 | Rechaza token vacío, basura, alterado, expirado o de otro secreto | ídem |
| UT-20 | Guarda recibo permitido con nombre seguro | `backend/pkg/utils/fileupload/fileupload_test.go` |
| UT-21 | Rechaza extensión no permitida | ídem |
| UT-22 | Bloquea path traversal | ídem |
| UT-23 | Migra base de la primera versión | `backend/pkg/repository/database/database_test.go` |
| UT-24 | Crea carpeta y esquema | ídem |
| IT-01 … IT-10 | API completa sobre SQLite real (salud, auth, CRUD, pagos, aislamiento, recibos, cambio de contraseña) | `backend/pkg/rest/api/api_test.go` |
| UT-F01 … UT-F05 | Cálculos financieros | `frontend/src/utils/finance.test.js` |
| UT-F06, UT-F07 | Token en peticiones, URL de recibo, cierre de sesión ante 401 | `frontend/src/config/api.test.js` |
| UT-F08, IT-F01 | Navegación al historial (refinamiento Maze) | `frontend/src/pages/History.test.js` |
| IT-F02 | Rutas protegidas | `frontend/src/App.test.js` |
