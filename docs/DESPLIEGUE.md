# Despliegue

## Opción A: Docker Compose (API + frontend)

Requiere Docker Desktop.

```bash
# Desde la raíz del repositorio. Define un secreto propio para los tokens:
echo JWT_SECRET=un-secreto-largo-y-aleatorio > .env
docker compose up -d --build
```

| Servicio | URL | Notas |
|----------|-----|-------|
| Frontend (nginx) | http://localhost:3000 | Compilado con `REACT_APP_API_URL=http://localhost:8080` |
| API | http://localhost:8080 | Health check en `/health` |

Los datos persisten en `backend/data/` (SQLite) y `backend/uploads/` (recibos). Git ignora ambas carpetas.

La imagen del backend ejecuta las pruebas antes de compilar; si alguna falla, el `docker compose build` se detiene.

## Opción B: sin Docker

Requiere Go 1.21+ y Node 20+. **No** hace falta gcc: el driver de SQLite está escrito en Go.

```bash
# API
cd backend
cp env.example .env          # y edita JWT_SECRET
go run ./cmd/server          # o: make run

# Frontend (otra terminal)
cd frontend
npm install
npm start                    # http://localhost:3000
```

## Variables de entorno del backend

| Variable | Por defecto | Descripción |
|----------|-------------|-------------|
| `PORT` | `8080` | Puerto HTTP |
| `DATABASE_PATH` | `./data/payvue.db` | Archivo SQLite (la carpeta se crea sola) |
| `UPLOAD_DIR` | `./uploads` | Carpeta de recibos |
| `JWT_SECRET` | secreto de desarrollo (con advertencia en el log) | **Obligatorio cambiarlo en producción** |
| `TOKEN_TTL_HOURS` | `24` | Duración de la sesión |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000` | Orígenes permitidos, separados por coma |
| `ENVIRONMENT` | `development` | Solo informativo (aparece en el log) |

## Frontend en Vercel

`frontend/vercel.json` compila con `@vercel/static-build` y redirige todas las rutas a `index.html`. Hay que definir `REACT_APP_API_URL` con la URL pública de la API, y en la API añadir el dominio de Vercel a `CORS_ALLOWED_ORIGINS`.

## Problemas frecuentes

| Síntoma | Causa | Solución |
|---------|-------|----------|
| El frontend vuelve al login en cada acción | El token expiró o cambió `JWT_SECRET` | Iniciar sesión de nuevo |
| Error de CORS en la consola del navegador | El origen del frontend no está en `CORS_ALLOWED_ORIGINS` | Añadirlo y reiniciar la API |
| `WARNING: JWT_SECRET no está definido` | Falta la variable | Definirla en `.env` |
| Usuarios de la primera versión no ven sus datos | Los registros antiguos tienen `user_id = 0` (creados sin usuario) | Asignarlos con un `UPDATE ... SET user_id = <id>` |
