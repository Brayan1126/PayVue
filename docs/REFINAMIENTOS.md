# Refinamientos derivados de la evaluación del prototipo

Este documento cierra el ciclo **prototipo → evaluación → análisis → refinamiento → verificación**. Parte de la prueba con usuarios hecha en Maze sobre el prototipo de Figma (Actividad 4) y de la revisión técnica del repositorio.

## 1. Datos de la evaluación (Maze, 6 participantes)

| Bloque | Resultado |
|--------|-----------|
| ¿Ha usado un software de gestión de dinero? | Sí 17 % (1) · No 83 % (5) |
| ¿Le gustaría una app gratuita de gestión de dinero? | 100 % "Sería genial, quiero mejorar mis hábitos" (6) |
| **Tarea:** desde el menú de inicio, ir al historial de ingresos | **Éxito 60 % · Abandono 40 % · Clics fuera de zona 59,2 % · Duración media 38,7 s** (5 respuestas) |
| ¿Fue sencillo llegar al historial de ingresos? | 100 % "Sí" (5) |
| Comentarios abiertos | "Vincularla con otras personas para ahorrar con amigos"; "Separar las fuentes de ingreso (dos negocios con gastos distintos)"; "Deberían mejorar la interfaz visual"; "Está excelente"; "Chévere" |

## 2. Análisis

### 2.1 Tarea "ir al historial de ingresos"

El mapa de navegación de Maze ("Navigation overview") muestra dos grupos. "Frame 2810658" y "Frame 2810526" son pantallas intermedias del prototipo de Figma, que por su posición en el recorrido parecen ser el menú lateral abierto:

- **Éxito (3 de 5):** Iniciar sesión → Inicio → Frame → **Historial** (4 pasos).
- **Abandono (2 de 5):** Iniciar sesión → Inicio → Frame → Inicio → Frame → **Agregar pagos** → Guardado → Inicio → abandono. Este grupo recorrió hasta 8 pasos sin llegar al historial.

Interpretación:

1. **El Dashboard sugiere un destino que no es clicable.** La pantalla de inicio tiene una tarjeta titulada literalmente "Historial de Ingresos", pero ni la tarjeta ni el título llevaban a ninguna parte. Un 59,2 % de clics fuera de las zonas activas indica que los usuarios hacían clic donde esperaban navegar. *Hipótesis:* buena parte de esos clics cayó sobre esa tarjeta. Maze no entrega el mapa de calor en el plan gratuito, así que se plantea como hipótesis y no como hecho medido.
2. **El historial no abría en ingresos.** En la aplicación, la opción de menú "Historial" abría la pestaña **Deudas**, de modo que llegar a los ingresos exigía un segundo clic. Quien buscaba "historial de ingresos" no veía ingresos al llegar.
3. **Lo que se dice no coincide con lo que se hace.** El 100 % dijo que fue sencillo, pero el 40 % no completó la tarea. Por eso se toman como fuente principal las métricas de comportamiento y no la autoevaluación.

### 2.2 Revisión técnica (retroalimentación de la Actividad 4)

| Hallazgo | Impacto |
|----------|---------|
| La API identificaba al usuario con un header `X-User-ID` que enviaba el propio cliente; sin el header devolvía los datos de **todos** los usuarios. | Cualquiera podía leer o modificar finanzas ajenas. |
| La edición y el borrado por `id` no verificaban al dueño. | Igual que el anterior. |
| `PRUEBAS_SOFTWARE.md` reportaba pruebas "✅ PASS" (unitarias, de integración y de carga) que no existían en el código. | Incoherencia documental: la evidencia no era verificable. |
| "Cambiar contraseña" simulaba el guardado y mostraba "¡Contraseña actualizada con éxito!" sin cambiar nada. "Recuperar contraseña" afirmaba haber enviado un correo. | La interfaz informaba al usuario de acciones que no ocurrían. |
| "Gastos por Mes" sumaba todas las cuotas en el mes actual; "Días restantes" fallaba con día de pago 31 en meses de 30 días. | Datos incorrectos en el Dashboard. |
| Al iniciar con una base de la primera versión, la creación de índices fallaba antes de la migración de `user_id`. | La API no arrancaba con datos antiguos. |

## 3. Refinamientos implementados

| ID | Cambio | Origen | Verificación |
|----|--------|--------|--------------|
| REF-01 | Enlace **"Ver historial de ingresos →"** en la tarjeta del Dashboard (y "Ver deudas →", "Ver pagos →" en las demás tarjetas). | Maze, punto 1 | IT-F01 |
| REF-02 | **Historial abre en Ingresos.** Pestañas reordenadas (Ingresos, Deudas, Pagos) con el número de registros, p. ej. "Ingresos (5)". | Maze, punto 2 | IT-F01, UT-F08 |
| REF-03 | Pestaña en la URL (`/history?tab=incomes`), de modo que cada vista se puede enlazar y abrir directamente. | Maze, puntos 1 y 2 | IT-F01 |
| REF-04 | Autenticación con **token JWT** firmado y con expiración; el usuario se toma del token. | Revisión técnica | UT-18, UT-19, IT-03, UT-F06, UT-F07, IT-F02 |
| REF-05 | **Verificación de propiedad** en todas las operaciones; un registro ajeno responde 404. | Revisión técnica | UT-08, UT-13, UT-16, UT-17, IT-06 |
| REF-06 | Recibos protegidos (solo el dueño), tipos permitidos, tamaño máximo, nombres saneados y sin archivos huérfanos. | Revisión técnica | UT-20–22, IT-05, IT-06, IT-09 |
| REF-07 | Endpoint real `POST /auth/change-password`; "Recuperar contraseña" ahora dice que la función no está disponible. | Revisión técnica | UT-25, IT-10 |
| REF-08 | Eliminar un pago devuelve el monto a la deuda; pago y saldo en una sola transacción. | Revisión técnica | IT-07, IT-08 |
| REF-09 | Cálculos del Dashboard corregidos y aislados en `utils/finance.js`: ingresos **del mes**, "Pagos por mes" con fechas reales, día 31 → último día del mes, próximas a vencer ordenadas. | Revisión técnica | UT-F01–F05 |
| REF-10 | Migración de bases antiguas en el orden correcto. | Revisión técnica | UT-23 |
| REF-11 | **57 pruebas automatizadas reales**; el documento de pruebas se rehízo con sus resultados reales. | Retroalimentación | Ver [PRUEBAS_SOFTWARE.md](PRUEBAS_SOFTWARE.md) |
| REF-12 | Driver SQLite en Go puro (sin gcc) y eliminación del código heredado de los servicios reader/writer. | Revisión técnica | Compilación con `CGO_ENABLED=0`, UT-23, UT-24 |

### Antes y después: llegar al historial de ingresos

| | Antes | Después |
|---|-------|---------|
| Desde el Dashboard | Menú → Historial (abre Deudas) → pestaña Ingresos: **2 clics** | Enlace "Ver historial de ingresos →": **1 clic** |
| Desde el menú | Historial → pestaña Ingresos: **2 clics** | Historial (abre Ingresos): **1 clic** |
| Tarjeta "Historial de Ingresos" | Sin acción | Tiene enlace visible |

## 4. Backlog (comentarios de usuarios que no se implementaron en esta iteración)

| ID | Historia | Origen | Motivo para posponerla |
|----|----------|--------|------------------------|
| HU-B1 | Clasificar ingresos y gastos por negocio o categoría. | Comentario de un participante | Requiere cambiar el modelo de datos (tabla de categorías) y los reportes. |
| HU-B2 | Ahorros compartidos con otras personas. | Comentario de un participante | Requiere usuarios vinculados y permisos compartidos; cambia el modelo de aislamiento. |
| HU-B3 | Rediseño visual. | Comentario de un participante | Se priorizaron la navegación y la seguridad. Los wireframes en `wireframes/` sirven de base. |
| HU-B4 | Recuperar la contraseña por correo. | Pantalla existente sin backend | Requiere servicio de correo y tokens de un solo uso. |
| HU-B5 | Sesión en cookie `HttpOnly` en lugar de `localStorage`. | Revisión técnica | Requiere cambiar CORS y CSRF. |

## 5. Validación pendiente

Las pruebas automatizadas confirman que el camino de 1 clic existe y que el historial abre en Ingresos. Falta confirmar con usuarios que el cambio reduce el abandono. Plan:

1. Repetir en Maze la misma tarea ("desde el inicio, ir al historial de ingresos") sobre la nueva versión, con al menos 5 participantes.
2. Comparar con la línea base: éxito 60 %, abandono 40 %, clics fuera de zona 59,2 %, 38,7 s.
3. Criterio de aceptación de RNF-05: éxito ≥ 80 % y clics fuera de zona ≤ 30 %.
