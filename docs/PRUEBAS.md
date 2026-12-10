# Pruebas y resultados

## Resumen

| Medida | Resultado |
|---|---|
| Funciones de prueba | **95** (8 paquetes) |
| Resultado | **Todas pasan** |
| Detector de carreras | `go test -race ./...` **limpio** |
| Concurrencia repetida | 6 pruebas × 30 repeticiones con `-race`: **ok** (`docs/evidencias/concurrencia_30_repeticiones.txt`) |
| Cobertura de `internal/` | **93,6 %** |
| Servidor real | `go run ./cmd/carga`: todas las verificaciones `[OK]` |
| Demostración manual | `docs/api.http`: 48 peticiones con el código esperado |

Salida real: `docs/evidencias/pruebas_resultado.txt`.

| Paquete | Cobertura propia |
|---|---|
| internal/api | 88,1 % |
| internal/asistencia | 94,9 % |
| internal/clases | 91,2 % |
| internal/membresias | 90,1 % |
| internal/pagos | 92,1 % |
| internal/socios | 86,7 % |
| internal/validacion | 91,7 % |
| internal/gimnasio | 60,8 % (el resto se ejercita desde las pruebas de `api`; el total cruzado es 93,6 %) |

## Cómo ejecutarlas

```bash
go test ./...                      # todo
go test -race ./...                # con detector de carreras
go test -race -cover ./...         # y cobertura
go test -v -run Aceptacion ./internal/api      # solo escenarios de aceptación
go test -race -count=30 -run Concurrencia ./internal/api
```

## Tipos de prueba

### 1. Pruebas unitarias (dominio)
Cada paquete prueba sus structs sin HTTP: validaciones, getters y setters (un setter inválido no cambia el objeto), descuentos y métodos de pago como implementaciones de interfaz, cupo de las clases, entradas/salidas, comisiones, `String()` de cada entidad y los límites de rango.

### 2. Pruebas de los servicios web (`httptest`)
Cada uno de los 28 servicios se prueba con peticiones HTTP reales sobre `httptest`: cuerpo JSON de entrada, código de estado, forma del JSON de salida y mensajes de error. Se comprueba además que:

- toda respuesta —incluidos 404 y 405— sea JSON;
- las listas vacías sean `[]` y no `null`;
- un cuerpo mayor de 1 MiB se rechace;
- los campos desconocidos y el JSON mal formado den 400;
- un `panic` dentro de un manejador no tumbe el servidor.

### 3. Escenarios de aceptación (pasos de usuario)
Escritos como lo haría un usuario: «crear un socio y luego consultarlo».

| Escenario | Pasos | Resultado esperado |
|---|---|---|
| **A1** Crear un socio y consultarlo | 1. El recepcionista registra a Ana Pérez. 2. Consulta al socio con el id recibido. | 201 con id 1; 200 con los mismos datos |
| **A2** Recorrido completo de un socio nuevo | Registrar → cotizar el plan mensual por 6 meses → contratar y pagar con tarjeta → programar spinning y reservar → entrar y salir → comprobante, clase y reporte reflejan todo | Cada paso responde con el código esperado y los datos encadenados coinciden |
| **A3** Sin membresía no se usa el gimnasio | 1. Sin membresía, reservar y entrar. 2. Contrata el plan. 3. Repite. | 403, 403; luego 201 y 201 |
| **A4** Clase llena y cancelación | Dos socios ocupan el cupo → un tercero es rechazado → el primero cancela → el tercero entra | 409 al tercero; luego 201; la clase queda llena en orden de llegada |
| **A5** Baja conserva el historial | El socio paga y entrena → se da de baja → no puede entrar ni pagar → su historial sigue → no sale en activos pero sí en todos → reactiva y vuelve a entrar | Historial intacto; 409/403 mientras está de baja; 201 al reactivar |
| **A6** Renovar una membresía vencida | Contrató hace meses (vencida) → no puede entrar → renueva → entra | 403; la renovación cuenta desde hoy; luego 201 |
| **A7** Datos inválidos no dejan rastro | Cédula y correo inválidos → corrige la cédula, deja el correo mal → ninguno creó un socio ni gastó un id → datos correctos | 400 señalando cada campo; el primer socio válido recibe el id 1 |

### 4. Pruebas de concurrencia
Cada una lanza goroutines que **esperan en una barrera** y arrancan a la vez, contra un servidor real (`httptest.NewServer`), y verifican una propiedad que no debe romperse:

| Prueba | Peticiones simultáneas | Propiedad verificada |
|---|---|---|
| Altas simultáneas | 100 altas de socios | 100 ids distintos, ninguno perdido ni repetido |
| Misma cédula | 50 altas con la misma cédula | exactamente **1 × 201** y **49 × 409** |
| Reservas sin sobreventa | 60 reservas para una clase de cupo 5 | exactamente 5 reservas aceptadas, 55 rechazadas |
| Doble entrada | 30 entradas del mismo socio | solo 1 entrada abierta |
| Pagos simultáneos | 100 pagos de $10 | los ingresos suman exactamente $1000 |
| Lecturas y escrituras mezcladas | lecturas y escrituras a la vez | sin errores y sin carreras |

A nivel de servicio, `TestServicioConcurrente` usa 200 goroutines y una clase de cupo 10.

**Con y sin candado.** Para demostrar que el candado es necesario se probó una copia sin él: `-race` reportó `DATA RACE` y, sin `-race`, aparecieron ids duplicados en 2 de 5 ejecuciones (`docs/evidencias/experimento_sin_mutex.txt`). Con `sync.RWMutex`, 30 repeticiones seguidas pasan limpias.

### 5. Pruebas de regresión (errores encontrados)
Una prueba por cada error de robustez E3–E6 y una para la serialización de la respuesta. Detalle en `docs/ERRORES.md`.

## Prueba con el servidor encendido

```bash
go run .                 # terminal 1
go run ./cmd/carga       # terminal 2
```

La herramienta crea 60 socios a la vez, les asigna membresía, lanza reservas simultáneas sobre un cupo limitado, 100 pagos de $10 y verifica el aumento exacto de ingresos y el rechazo de cédulas repetidas. Imprime `[OK   ]` o `[FALLO]` por verificación y termina con código 1 si algo falla.

## Qué no se prueba
El sistema guarda los datos en memoria, por lo que no hay pruebas de persistencia. Tampoco hay pruebas de rendimiento con miles de usuarios: la herramienta de carga valida corrección bajo concurrencia, no capacidad.
