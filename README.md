# WelsSoft Transporte — Sistema de Gestión de Sucursales

Sistema web full-stack en arquitectura **monorepo** para la gestión logística de sucursales, diseñado para despliegue en producción bajo HTTPS en **`https://transporte.welssoft.net`**.

---

## 1. Arquitectura del Proyecto

El sistema mantiene una separación estricta de responsabilidades entre una **API REST JSON pura en Go** y una **SPA en Angular con Standalone Components**:

- **Backend (`/backend` — Go + Echo v5 + GORM + PostgreSQL):**
  - API JSON pura sin HTML ni CSS embebido.
  - Arquitectura en capas con Inyección de Dependencias (DI) por constructor (`models` -> `repository` -> `middleware` -> `handlers` -> `main.go`).
  - **Autenticación y Seguridad de Sesión:**
    - Contraseñas almacenadas con `bcrypt` (seeder inicial `admin` / `Admin2026*`).
    - Sesiones persistidas en PostgreSQL (`sessions`) y firmadas con `HMAC-SHA256` usando `SESSION_SECRET`.
    - Cookie de sesión `session_id` con flags `HttpOnly: true`, `Secure: true`, `SameSite: Lax` y `Path: "/"`.
    - **Prevención de Session Fixation:** cada login exitoso invalida cualquier sesión previa y regenera un `session_id` y un `XSRF-TOKEN` criptográficamente nuevos.
    - **Protección CSRF / XSRF:** en el login se emite la cookie legible `XSRF-TOKEN`; toda petición mutadora (`POST`, `PUT`, `DELETE`) protegida exige la cabecera `X-XSRF-TOKEN` coincidente (`403 Forbidden` si falta o no coincide).
    - **CORS estricto:** configurado con `AllowCredentials: true`, origen explícito (`ALLOWED_ORIGIN`) y cabeceras permitidas (`Content-Type`, `X-XSRF-TOKEN`, `Origin`, `Accept`).

- **Frontend (`/frontend` — Angular + TypeScript + Standalone Components):**
  - Separación estricta de archivos (`.ts`, `.html` y `.css` independientes en cada componente) y hoja global de variables CSS (`src/styles.css`).
  - `localStorage` almacena **únicamente el nombre del usuario** para mostrarlo en la barra superior de bienvenida; toda validación real de sesión se ejecuta contra el backend (`GET /api/me` mediante `authGuard` y en cada petición HTTP).
  - `authInterceptor` adjunta `withCredentials: true`, lee la cookie `XSRF-TOKEN` para enviarla en `X-XSRF-TOKEN`, reintenta peticiones `GET` ante fallos transitorios de red/5xx y redirige automáticamente a `/login` al recibir `401 Unauthorized`.

---

## 2. Estructura de Carpetas

```text
logistica-angular/
├── .env.example
├── .gitignore
├── pruebas.http
├── README.md
├── backend/
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── sucursal_handler.go
│   │   └── handlers_test.go
│   ├── middleware/
│   │   └── auth_middleware.go
│   ├── models/
│   │   └── models.go
│   ├── repository/
│   │   ├── session_repository.go
│   │   ├── sucursal_repository.go
│   │   └── usuario_repository.go
│   └── security/
│       └── session.go
└── frontend/
    ├── angular.json
    ├── package.json
    ├── tsconfig.json
    ├── tsconfig.app.json
    ├── public/
    │   └── favicon.svg
    └── src/
        ├── index.html
        ├── main.ts
        ├── styles.css
        ├── environments/
        │   ├── environment.ts
        │   └── environment.prod.ts
        └── app/
            ├── app.component.{ts,html,css}
            ├── app.config.ts
            ├── app.routes.ts
            ├── core/
            │   ├── guards/auth.guard.ts
            │   ├── interceptors/auth.interceptor.ts
            │   ├── models/{auth.model.ts,sucursal.model.ts}
            │   └── services/{auth.service.ts,sucursal.service.ts}
            ├── shared/
            │   ├── components/form-field/form-field.component.{ts,html,css}
            │   └── layouts/main-layout/main-layout.component.{ts,html,css}
            └── pages/
                ├── login/login.component.{ts,html,css}
                └── sucursales/sucursales.component.{ts,html,css}
```

---

## 3. Variables de Entorno

Copia `.env.example` a `.env` antes de iniciar el backend (nunca subas `.env` al repositorio):

| Variable | Descripción | Ejemplo Desarrollo | Ejemplo Producción |
| :--- | :--- | :--- | :--- |
| `DB_DSN` | Cadena de conexión PostgreSQL | `postgres://postgres:postgres@localhost:5432/logistica_db?sslmode=disable` | `postgres://user:pass@db:5432/logistica_db?sslmode=require` |
| `SESSION_SECRET` | Secreto criptográfico para firmar `session_id` | Cadena aleatoria de 32+ caracteres | Cadena aleatoria de 64+ caracteres |
| `ALLOWED_ORIGIN` | Origen permitido por CORS (sin `/` final) | `http://localhost:4200` | `https://transporte.welssoft.net` |
| `COOKIE_SECURE` | Flag `Secure` de cookies (`true` por defecto) | `true` (o `false` solo para HTTP plano sin TLS) | `true` |
| `PORT` | Puerto HTTP del backend Go | `8086` | `8086` |

---

## 4. Instrucciones de Ejecución Paso a Paso

### Requisitos previos
- **Go** `1.22+`
- **PostgreSQL** `15+` con una base de datos creada (ej. `logistica_db`)
- **Node.js** `20+` y **npm**

### Paso 1: Configurar entorno y base de datos
1. Crear la base de datos en PostgreSQL:
   ```sql
   CREATE DATABASE logistica_db;
   ```
2. Copiar `.env.example` a `.env` en la raíz del proyecto y completar `DB_DSN`, `SESSION_SECRET` y `ALLOWED_ORIGIN`.

### Paso 2: Levantar el Backend (Go - Puerto 8086)
```bash
cd backend
go mod download
go test -v ./...
go run .
```
Al iniciar, GORM ejecutará `AutoMigrate` sobre las tablas `usuarios`, `sucursales` y `sessions`, y creará automáticamente el usuario inicial si no existe:
- **Usuario:** `admin`
- **Contraseña:** `Admin2026*`

### Paso 3: Levantar el Frontend (Angular - Puerto 4200)
```bash
cd frontend
npm install
npm start
```
Accede en tu navegador a `http://localhost:4200`.

### Compilación para Producción (`https://transporte.welssoft.net`)
- **Backend:**
  ```bash
  cd backend
  go build -o server .
  ```
- **Frontend:**
  ```bash
  cd frontend
  npm run build
  ```
  Los artefactos estáticos quedan en `frontend/dist/logistica-frontend/browser` listos para servirse detrás de Nginx/Caddy con TLS y proxy inverso de `/api` hacia `http://127.0.0.1:8086`.

---

## 5. Pruebas de API y Seguridad

El archivo [`pruebas.http`](./pruebas.http) contiene la batería completa para **VS Code REST Client** o **Postman**:
1. Login fallido (`401 Unauthorized`)
2. Acceso sin sesión (`401 Unauthorized`)
3. Login exitoso (`200 OK` + cookies `session_id` y `XSRF-TOKEN`)
4. Validación de sesión (`GET /api/me` -> `200 OK`)
5. Rechazo de petición `POST` sin cabecera `X-XSRF-TOKEN` (`403 Forbidden`)
6. CRUD completo de sucursales (`POST` `201`, `GET` `200`, `PUT` `200`, `DELETE` `200`)
7. Cierre de sesión (`POST /api/logout` -> `200 OK`) y verificación posterior (`401 Unauthorized`)

---

## 6. Evidencias de Funcionamiento / GIF

> Espacio reservado para capturas de pantalla y GIF demostrativo del flujo completo (Login, validación de sesión `/api/me`, CRUD de sucursales, inspección de cookies `HttpOnly` / `XSRF-TOKEN` y Logout).

- **GIF Flujo Completo (Login + CRUD Sucursales + Logout):**
  `![Demo Flujo Completo](./docs/evidencia-flujo.gif)` *(agregar archivo tras grabación)*
- **Evidencia de Cookies Seguras y Cabecera X-XSRF-TOKEN (DevTools):**
  `![Evidencia Seguridad Cookies](./docs/evidencia-cookies.png)` *(agregar captura)*
