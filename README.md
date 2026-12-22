# Impresión de Etiquetas — Backend

API en Go para la gestión de piso de venta, impresión de etiquetas ZPL (en lote y bajo demanda), auditoría de precios/inventario contra RMH y administración de usuarios con control de roles.

## Stack Tecnológico

- **Lenguaje:** Go 1.27+
- **HTTP:** Echo v5 (`github.com/labstack/echo/v5`)
- **Base de datos:** SQL Server con Bun ORM (`github.com/uptrace/bun`)
  - Conexión principal (lectura/escritura + migraciones)
  - Conexión secundaria RMH (estrictamente solo lectura, `SELECT ... WITH (NOLOCK)`, sin migraciones)
- **Validación:** Zog (`github.com/Oudwins/zog`)
- **Logging:** `log/slog` con rotación vía `lumberjack`

## Estructura del Proyecto

```text
backend/
├── main.go
├── cmd/
│   └── print-agent/              # Agente local Windows para impresión USB (Zebra ZT230)
└── internal/
    ├── config/                   # Carga de variables de entorno (.env)
    ├── domain/                   # Modelos y errores de dominio
    ├── logger/                   # Configuración de logs
    ├── platform/
    │   ├── database/             # Conexiones SQL Server (principal y RMH) y migraciones
    │   ├── erp/                  # Cliente HTTP de respaldo para consulta de precios
    │   └── http/
    │       ├── handlers/         # Controladores HTTP + schemas Zog
    │       ├── middleware/       # JWTAuth (verificación en vivo) y RequireAdmin
    │       └── routes/           # Registro de rutas públicas e internas
    ├── repository/               # Repositorios SQL Server (principal y RMH solo lectura)
    └── services/                 # Lógica de negocio, ZPL Builder y cron diario
```

## Variables de Entorno

Crea un archivo `.env` en `backend/`:

```env
APP_NAME="Impresion Etiquetas"
APP_CORS="http://localhost:5173"
PORT=8000

CONSULTAN_API_URL=https://consulta.ejemplo.com
WEB_API_URL=https://web.ejemplo.com

LOG_FILE_NAME=logs/app.log
LOG_MAX_SIZE_MB=10
LOG_MAX_BACKUPS=3
LOG_MAX_AGE=7
LOG_COMPRESS=true

# Base de datos principal
SQLSERVER_HOST=<host>
SQLSERVER_PORT=1433
SQLSERVER_USER=<usuario>
SQLSERVER_PASSWORD=<password>
SQLSERVER_DATABASE=<base_de_datos>
SQLSERVER_ENCRYPT=true
SQLSERVER_TRUST_SERVER_CERTIFICATE=true
SQLSERVER_CONNECTION_TIMEOUT=30
SQLSERVER_RECONNECTION_ATTEMPTS=5
RUN_MIGRATIONS=true

# Base de datos RMH (solo lectura)
SQLSERVER_RMH_HOST=<host_rmh>
SQLSERVER_RMH_PORT=1433
SQLSERVER_RMH_USER=<usuario_solo_lectura>
SQLSERVER_RMH_PASSWORD=<password_rmh>
SQLSERVER_RMH_DATABASE=<base_de_datos_rmh>
SQLSERVER_RMH_ENCRYPT=true
SQLSERVER_RMH_TRUST_SERVER_CERTIFICATE=true
SQLSERVER_RMH_CONNECTION_TIMEOUT=30
SQLSERVER_RMH_RECONNECTION_ATTEMPTS=5

# JWT
JWT_SECRET=<clave_secreta_jwt>
JWT_ACCESS_EXPIRY_MINUTES=5
JWT_REFRESH_EXPIRY_DAYS=7
```

## Comandos

```bash
# Ejecutar servidor
go run .

# Compilar
go build ./...

# Análisis estático
go vet ./...

# Ejecutar pruebas
go test ./...
```

## Módulos y Rutas Principales

### Público
- `GET /api/check-price?code=...` — Consulta pública de precios.

### Autenticación (`/api/v1/internal/auth`)
- Bootstrap del primer usuario (rol `admin`), login, refresh token, preguntas de seguridad y recuperación de contraseña.
- Cada petición autenticada valida en base de datos que el usuario siga activo (`is_active = 1`) y aplica su rol actual en tiempo real.

### Operación Interna (requiere JWT activo: `admin` u `operator`)
- **Piso de venta:** CRUD y reordenamiento de pasillos, góndolas, niveles e ítems.
- **Impresión:** Previsualización y generación de ZPL continuo por góndola/nivel, validación e impresión bajo demanda con bloqueo `HTTP 409` sin inventario (y confirmación explícita `certified: true`).

### Administración (requiere rol `admin`)
- **Auditoría y tolerancia:** Configuración de rango de aceptación (`amount_usd`, `amount_bs`, `percent`), hora del cron diario (`America/Caracas`, recarga en caliente), alertas de precios desfasados/promociones vencidas (ventana de 7 días), ejecución manual y reimpresión masiva de desfasados.
- **Usuarios (`/api/v1/internal/users`):** Listado, creación (`admin` / `operator`), edición e inhabilitación/reactivación (soft delete con protección contra auto-inhabilitación y eliminación del último `admin` activo).

## Notas de Seguridad

- La conexión a **RMH** es estrictamente de **solo lectura**: únicamente ejecuta `SELECT ... WITH (NOLOCK)` sobre `[dbo].[...]` sin migraciones ni escrituras.
- Los registros en `printed_items` se actualizan (`UPSERT` por `sap_code` / `ean_code`) únicamente tras generar el ZPL correctamente.
