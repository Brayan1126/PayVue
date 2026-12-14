# PayVue Frontend

Interfaz web de PayVue en **React 19** (Create React App). Consume la API de [backend/](../backend/).

**Librerías principales:** react-router-dom 7 · axios · Chart.js + react-chartjs-2 · Bootstrap 5 · MUI · SweetAlert2

## Ejecutar

Requiere Node 20+.

```bash
npm install
npm start          # http://localhost:3000
```

La API se toma de `REACT_APP_API_URL` (por defecto `http://localhost:8080`).

### Modo demo sin backend

Crea `frontend/.env.local` con:

```env
REACT_APP_MOCK_API=true
```

y reinicia `npm start`. El login acepta cualquier email y contraseña, y las pantallas cargan datos de ejemplo de [src/config/mockApi.js](src/config/mockApi.js). Los cambios viven en memoria y se pierden al recargar la página. Git ignora `.env.local`.

| Variable | Descripción | Por defecto |
|----------|-------------|-------------|
| `REACT_APP_API_URL` | URL de la API | `http://localhost:8080` |
| `REACT_APP_MOCK_API` | `true` usa datos de ejemplo | sin definir |

Las variables de CRA se fijan al compilar: hay que reiniciar `npm start` o volver a hacer el build después de cambiarlas.

## Sesión

1. El login guarda `{ user_id, email, token }` en `localStorage`.
2. [src/config/api.js](src/config/api.js) añade `Authorization: Bearer <token>` a cada petición.
3. Si la API responde **401** (token expirado o inválido), se borra la sesión y se vuelve al login.
4. `PrivateRoute` exige que exista un token.

## Pantallas

| Ruta | Página | Notas |
|------|--------|-------|
| `/` | Login | |
| `/register` | Registro | |
| `/forgot-password` | Recuperar contraseña | Indica que la función aún no está disponible (backlog) |
| `/dashboard` | Dashboard | Ingresos del mes, cuotas, ahorro, gráficas y enlaces "Ver historial…" |
| `/add-debt` · `/add-income` · `/add-payment` | Formularios | El pago solo lista deudas pendientes |
| `/history?tab=incomes\|debts\|payments` | Historial | Abre en Ingresos por defecto; filtros, edición, eliminación y visor de recibos |
| `/change-password` | Cambiar contraseña | Usa `POST /auth/change-password` |

## Pruebas

```bash
npm run test:ci        # 22 pruebas
npm run test:coverage  # con cobertura
```

| Archivo | Qué prueba |
|---------|------------|
| `src/utils/finance.test.js` | Cálculos del Dashboard (ingresos del mes, días hasta el pago, cuotas, pagos por mes) |
| `src/config/api.test.js` | Token en cada petición, URL de recibos, cierre de sesión ante 401 |
| `src/pages/History.test.js` | Enlace Dashboard → historial de ingresos y pestaña por defecto (refinamiento tras Maze) |
| `src/App.test.js` | Rutas protegidas |

`package.json` define un `moduleNameMapper` porque Jest 27, el que trae CRA, no resuelve los `exports` de axios 1 ni de react-router 7.

## Build

```bash
npm run build      # genera build/
```

- **Docker:** el [Dockerfile](Dockerfile) compila con Node 20 y sirve el build con nginx.
- **Vercel:** ver [vercel.json](vercel.json).
