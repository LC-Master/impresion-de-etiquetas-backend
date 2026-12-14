# Print Agent (Windows)

Agente local HTTP para Windows encargado de listar impresoras instaladas y enviar comandos ZPL en modo `RAW` a impresoras Zebra desde el navegador.

## Requisitos

- Sistema operativo: **Windows** (usa la API de servicios de Windows y el spooler nativo de impresión).
- Go **1.27+** (solo para compilar).

## Compilación

Desde la carpeta `backend`:

```powershell
go build -o print-agent.exe ./cmd/print-agent
```

## Instalación y uso como servicio de Windows

Al ejecutar `print-agent.exe` **una sola vez sin argumentos** (por ejemplo, con doble clic):

1. Si no tiene permisos de administrador, solicita elevación mediante UAC (`runas`).
2. Registra el servicio en Windows con inicio automático (`StartAutomatic`), por lo que arranca automáticamente al encender o reiniciar la PC:
   - **Nombre del servicio:** `ImpresionEtiquetasPrintAgent`
   - **Nombre visible:** `Impresion Etiquetas Print Agent`
   - **Descripción:** `Agente local de impresion ZPL para impresoras Zebra`
3. Configura acciones de recuperación ante fallos (reinicio automático a los 5 s, 15 s y 30 s).
4. Inicia el servicio de inmediato. Si el servicio ya existía, actualiza su configuración e inicia si estaba detenido.

### Comandos opcionales por consola

| Comando | Descripción |
| :--- | :--- |
| `print-agent.exe` | Instala (o actualiza) e inicia el servicio de Windows. |
| `print-agent.exe console` (o `run`) | Ejecuta el servidor HTTP en primer plano sin instalar el servicio. |
| `print-agent.exe uninstall` (o `remove`) | Detiene y elimina el servicio de Windows (solicita UAC si es necesario). |

## Configuración

| Variable de entorno | Valor por defecto | Descripción |
| :--- | :--- | :--- |
| `PRINT_AGENT_ADDR` | `127.0.0.1:19100` | Dirección y puerto donde escucha el servidor HTTP local. |

## Logs

El agente genera su propio archivo de logs en formato JSON (`slog`) en la misma carpeta del ejecutable:

- **Archivo:** `app.log` (junto a `print-agent.exe`).
- **Rotación (`lumberjack`):**
  - Tamaño máximo por archivo: `10 MB`
  - Respaldos retenidos: `5`
  - Antigüedad máxima: `30 días`
  - Compresión: activada (`.gz`)
- En modo consola (`console` / `run`), los logs se escriben tanto en `stdout` como en `app.log`. En modo servicio, se escriben únicamente en `app.log`.

## Endpoints HTTP

Todas las respuestas incluyen cabeceras CORS (`Access-Control-Allow-Origin: *`, `Access-Control-Allow-Private-Network: true`).

### `GET /health`
Verifica que el agente está activo.

Respuesta `200 OK`:
```json
{ "status": "ok" }
```

### `GET /printers`
Devuelve los nombres de las impresoras instaladas en Windows.

Respuesta `200 OK`:
```json
{ "printers": ["ZDesigner ZD220-203dpi ZPL"] }
```

### `POST /print`
Envía contenido ZPL en bruto (`RAW`) a la impresora indicada.

Cuerpo de la petición:
```json
{
  "printer_name": "ZDesigner ZD220-203dpi ZPL",
  "zpl": "^XA^FO50,50^ADN,36,20^FDTest^FS^XZ"
}
```

Respuesta `200 OK`:
```json
{ "status": "ok", "bytes": 38 }
```
