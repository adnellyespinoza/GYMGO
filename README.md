# GymGo — Sistema de gestión de gimnasio con servicios web

**Evaluación en contacto con el docente · Generación de servicios web del sistema**
Programación Orientada a Objetos (Go) · UIDE · Diciembre de 2026

| | |
|---|---|
| **Autor** | Adnelly Espinoza (trabajo individual) |
| **Correo** | adnellyespinoza@gmail.com |
| **Fecha de entrega** | 13 de diciembre de 2026 |
| **Repositorio** | https://github.com/adnellyespinoza/GYMGO |
| **Lenguaje** | Go 1.22 o superior · solo biblioteca estándar (sin paquetes de terceros) |

## Objetivo

Convertir el sistema de gimnasio de las etapas anteriores en un **servidor web** que recibe y responde **JSON** por HTTP, manteniendo la programación orientada a objetos (structs, encapsulación, errores tipados e interfaces) y garantizando que **varias peticiones simultáneas** no corrompen los datos.

GymGo permite a un gimnasio pequeño o mediano saber quién es socio, hasta cuándo tiene vigente su membresía, a qué clases está inscrito, cuándo asistió y cuánto dinero ingresó.

## Funcionalidades principales

- **Socios:** registrar (con cédula ecuatoriana validada), consultar, listar, actualizar, dar de baja y reactivar. La baja conserva el historial.
- **Planes y membresías:** crear planes, asignar y renovar membresías, y **cotizar** con descuentos intercambiables (ninguno, por permanencia, promocional).
- **Clases grupales:** crear clases con cupo, reservar y cancelar. El cupo nunca se sobrevende, ni con cientos de peticiones simultáneas.
- **Asistencia:** registrar entrada y salida (exige membresía vigente), ver el historial y quién está dentro ahora.
- **Pagos:** registrar con comisión según el método (efectivo, tarjeta, transferencia), comprobantes, historial por socio y reporte de ingresos.

## Los 28 servicios web

Todos reciben y devuelven JSON. Los errores siempre tienen la forma `{"error": "...", "campo": "..."}` (el campo aparece cuando el problema es un dato concreto).

| # | Método y ruta | Qué hace | Códigos |
|---|---|---|---|
| 1 | `GET /salud` | Comprueba que el servidor responde | 200 |
| 2 | `POST /socios` | Registra un socio | 201, 400, 409 |
| 3 | `GET /socios` | Lista socios (`?estado=activos` o `todos`) | 200 |
| 4 | `GET /socios/{id}` | Consulta un socio | 200, 404 |
| 5 | `PUT /socios/{id}` | Actualiza nombre y/o correo (atómico) | 200, 400, 404 |
| 6 | `DELETE /socios/{id}` | Da de baja (conserva el historial) | 200, 404, 409 |
| 7 | `POST /socios/{id}/reactivar` | Reactiva un socio dado de baja | 200, 404, 409 |
| 8 | `POST /planes` | Crea un plan | 201, 400, 409 |
| 9 | `GET /planes` | Lista los planes por precio | 200 |
| 10 | `GET /planes/{nombre}/cotizacion` | Cotiza (`?periodos=&descuento=ninguno\|permanencia\|promocional&porcentaje=`) | 200, 400, 404 |
| 11 | `POST /socios/{id}/membresia` | Asigna una membresía | 201, 400, 404, 409 |
| 12 | `GET /socios/{id}/membresia` | Consulta la membresía y los días restantes | 200, 404 |
| 13 | `POST /socios/{id}/membresia/renovar` | Renueva (si venció, cuenta desde hoy) | 200, 404 |
| 14 | `POST /clases` | Crea una clase con cupo | 201, 400 |
| 15 | `GET /clases` | Lista las clases por horario | 200 |
| 16 | `GET /clases/{id}` | Consulta una clase y sus cupos | 200, 404 |
| 17 | `POST /clases/{id}/reservas` | Reserva un cupo | 201, 403, 404, 409 |
| 18 | `DELETE /clases/{id}/reservas/{socio_id}` | Cancela una reserva | 200, 404 |
| 19 | `POST /socios/{id}/entrada` | Registra la entrada al gimnasio | 201, 403, 404, 409 |
| 20 | `POST /socios/{id}/salida` | Registra la salida | 200, 404, 409 |
| 21 | `GET /socios/{id}/asistencias` | Historial de visitas (`?desde=&hasta=`) | 200, 404 |
| 22 | `GET /asistencia/presentes` | Quiénes están dentro ahora | 200 |
| 23 | `GET /metodos-pago` | Métodos de pago y su comisión | 200 |
| 24 | `POST /pagos` | Registra un pago | 201, 400, 404 |
| 25 | `GET /pagos/{id}` | Consulta un pago | 200, 404 |
| 26 | `GET /pagos/{id}/comprobante` | Comprobante de un pago | 200, 404 |
| 27 | `GET /socios/{id}/pagos` | Pagos de un socio | 200, 404 |
| 28 | `GET /reportes/ingresos` | Total de ingresos y desglose por método (`?desde=&hasta=`) | 200, 400 |

Además `GET /` devuelve un índice con la lista de servicios.

### Ejemplo

```
POST /socios
{"nombre":"Ana Pérez","cedula":"0912345675","correo":"ana@correo.com"}

201 Created
{"id":1,"nombre":"Ana Pérez","cedula":"0912345675","correo":"ana@correo.com","activo":true,"fecha_alta":"2026-12-08T21:29:20-05:00"}
```

```
POST /pagos
{"socio_id":1,"monto":100,"metodo":"tarjeta"}

201 Created
{"id":1,"socio_id":1,"monto":100,"comision":3.5,"total":103.5,"metodo":"tarjeta","fecha":"..."}
```

Si se repite el mismo registro: `409 {"error":"registrar socio con cédula 0912345675: ya existe un socio con esa cédula"}`.

## Cómo ejecutarlo

Requiere Go 1.22 o superior (`go version` para comprobarlo).

```bash
go run .                       # inicia el servidor en http://localhost:8080
go run . -addr :9000           # otro puerto (también sirve la variable PORT)
```

Detener con `Ctrl+C`: el servidor termina las peticiones en curso y se apaga ordenadamente.

**Probar los servicios** — abra `docs/api.http` en VS Code con la extensión *REST Client* y pulse *Send Request* sobre cada petición (48 peticiones en orden, con el código esperado en cada título). También funciona con `curl` o Postman.

**Probar la concurrencia contra el servidor real** (con el servidor encendido):

```bash
go run ./cmd/carga             # cientos de peticiones simultáneas y verificación de los resultados
```

**Pruebas automáticas:**

```bash
go build ./...
go vet ./...
go test ./...                  # todas las pruebas
go test -race ./...            # con detector de condiciones de carrera
go test -race -cover ./...     # y cobertura
```

> En Windows `go test -race` necesita un compilador de C (gcc). Si no lo tiene, use `go test ./...`; en este repositorio las pruebas con `-race` se ejecutaron y pasaron limpias.

La demostración de consola de la etapa 2 sigue disponible: `go run ./cmd/demo`.

## Arquitectura

```
gymgo/
├── main.go                  # servidor: puerto, tiempos límite, apagado ordenado, planes iniciales
├── cmd/
│   ├── demo/                # demostración de consola (etapa 2)
│   └── carga/               # herramienta de carga concurrente contra el servidor
├── internal/
│   ├── api/                 # capa HTTP: rutas, JSON, errores → códigos, middleware
│   ├── gimnasio/            # Servicio (fachada con sync.RWMutex) y DTO con etiquetas json
│   ├── socios/ membresias/ clases/ asistencia/ pagos/   # dominio (structs e interfaces)
│   └── validacion/          # reglas y límites de negocio, error tipado ErrorCampo
└── docs/
    ├── Informe_GymGo.pdf    # informe completo
    ├── api.http             # peticiones de demostración
    ├── PRUEBAS.md           # pruebas y resultados
    ├── ERRORES.md           # errores encontrados y cómo se corrigieron
    ├── DECISIONES_DISENO.md # decisiones de la etapa 2 (structs, slices/maps, interfaces)
    ├── diagramas/           # diagramas de clases (.mmd y .png)
    └── evidencias/          # salidas reales de los experimentos
```

Tres capas: **api** traduce HTTP ↔ JSON; **gimnasio** aplica el candado y convierte entidades en DTO; el **dominio** contiene las reglas y no sabe nada de HTTP.

### Diagramas de clases

Generados a partir del código (carpeta `docs/diagramas/`): modelo de dominio, interfaces y sus implementaciones, y arquitectura por capas.

![Modelo de dominio](docs/diagramas/1_modelo_de_dominio.png)

## Decisiones técnicas importantes

1. **La programación orientada a objetos se mantiene.** Las entidades (`Socio`, `Clase`, `Pago`…) conservan sus campos **privados**. Como `encoding/json` no puede leer campos privados, la capa `gimnasio` los copia a **DTO** (objetos de transferencia) con etiquetas `json`. Así la encapsulación sigue intacta y además el JSON es independiente del modelo interno.
2. **Concurrencia con un solo `sync.RWMutex`.** Cada petición HTTP corre en su propia goroutine. `gimnasio.Servicio` protege todo el sistema con un candado de lectura/escritura: las escrituras son exclusivas y las lecturas pueden ser simultáneas. Se eligió un candado único (y no uno por módulo) porque las reglas cruzan módulos —reservar una clase consulta la membresía y el estado del socio— y varios candados exigirían un orden para evitar bloqueos mutuos. Los DTO son copias, de modo que ningún manejador toca datos compartidos fuera del candado.
3. **Polimorfismo con interfaces.** `membresias.Descuento` (tres políticas) y `pagos.MetodoPago` (tres métodos) permiten añadir un caso nuevo sin modificar el código que los usa. Las interfaces pequeñas (`ConsultaSocios`, `ValidadorMembresia`) las define quien las consume.
4. **Errores tipados → códigos HTTP.** Los errores del dominio (`ErrNoEncontrado`, `ErrCupoAgotado`, `ErrorCampo`…) se traducen con `errors.Is` / `errors.As`: datos inválidos 400, no existe 404, sin permiso 403, conflicto 409. Un error inesperado devuelve 500 con mensaje genérico (no se filtran detalles internos).
5. **Entradas hostiles.** Cuerpo máximo de 1 MiB, JSON estricto (campos desconocidos rechazados), límites de negocio (precio ≤ 100 000, cupo ≤ 500, periodos 1..120…), rechazo de `NaN`/`Inf`, y la respuesta se serializa **antes** de escribirse para no devolver nunca un 200 con cuerpo vacío. Los límites los descubrió una sonda de pruebas (ver `docs/ERRORES.md`).
6. **Servidor robusto:** tiempos límite de lectura y escritura, recuperación ante `panic` (un fallo no tumba el servidor), registro de cada petición y apagado ordenado.

### Formatos de fecha

Se aceptan `2026-12-13T10:30:00-05:00` (RFC 3339), `2026-12-13T10:30:00`, `2026-12-13T10:30`, `2026-12-13 10:30` y `2026-12-13`. Sin zona horaria se interpreta como UTC. En el filtro `hasta`, una fecha sin hora incluye todo ese día. Una membresía comienza en el instante de su contratación: una entrada anterior a ese momento se rechaza con 403.

### Datos que no se guardan

El sistema trabaja en memoria: al detener el servidor los datos se pierden. Es una decisión de alcance de este curso; el diseño con interfaces permitiría cambiar el almacenamiento más adelante.

## Pruebas

**95 funciones de prueba** en 8 paquetes, **cobertura 93,6 %** del código de `internal/`, todo con `-race` limpio. Incluye pruebas unitarias del dominio, pruebas de cada servicio con `net/http/httptest`, 7 escenarios de aceptación escritos como pasos de usuario, 6 pruebas de concurrencia (con barrera para que arranquen a la vez) y pruebas de regresión de los errores encontrados.

Detalle completo en [`docs/PRUEBAS.md`](docs/PRUEBAS.md); errores encontrados y su corrección en [`docs/ERRORES.md`](docs/ERRORES.md).

## Historial del proyecto

| Etapa | Contenido |
|---|---|
| Aprendizaje Autónomo 1 | Planeación: objetivo, alcance, módulos y paquetes |
| Aprendizaje Autónomo 2 | Structs, métodos, encapsulación, errores e interfaces ([decisiones](docs/DECISIONES_DISENO.md)) |
| **Evaluación en contacto con el docente** | **Servicios web JSON, concurrencia, pruebas, informe y video (este repositorio)** |

## Aprendizajes y mejoras posibles

- Los datos se pierden al apagar: añadir una base de datos detrás de interfaces de repositorio.
- Autenticación y roles (administrador / recepción) con un middleware.
- Candados más finos o fragmentados si el volumen creciera mucho.
- Paginación en los listados.
