# Errores encontrados y cómo se corrigieron

Este documento reúne los errores reales que aparecieron mientras se construía y se probaba el sistema. Cada uno tiene una prueba que lo reproduce, para que no vuelva a ocurrir.

## Resumen

| # | Dónde | Error | Gravedad | Corrección | Prueba que lo vigila |
|---|---|---|---|---|---|
| E1 | Etapa 2, demo | La fecha de fin se imprimía como «02/01/2026» fija | Baja | Formato de fecha de Go corregido a `02/01/2006` | Revisión de la salida de `cmd/demo` |
| E2 | Concurrencia | Sin candado: **condición de carrera** e ids duplicados | **Alta** | `sync.RWMutex` en `gimnasio.Servicio` | `TestConcurrencia_*` con `-race` |
| E3 | `GET /planes/{n}/cotizacion` | `periodos=9223372036854775807` desbordaba el entero: respuesta 200 con total absurdo y sin descuento | **Alta** | Límite 1..120 periodos | `TestRobustez_CotizarConPeriodosFueraDeRango` |
| E4 | `POST /pagos` y `GET /reportes/ingresos` | Dos pagos de 1,7e308 sumaban `+Inf`; el reporte devolvía **200 con cuerpo vacío** | **Alta** | Monto máximo 100 000 + el servidor serializa antes de responder | `TestRobustez_PagoConMontoFueraDeRango`, `TestRobustez_ResponderNuncaDevuelveExitoConCuerpoVacio` |
| E5 | `POST /planes` | Se aceptaban precio 1e300 y duración `MaxInt64` | Media | Precio ≤ 100 000 y duración ≤ 3650 días | `TestRobustez_PlanFueraDeRango` |
| E6 | `POST /clases` | Se aceptaba un cupo `MaxInt64` | Media | Cupo ≤ 500 | `TestRobustez_ClaseConCupoFueraDeRango` |

## Detalle

### E1 · Fecha literal en la demostración (Etapa 2)
`fin.Format("02/01/2026")` imprimía siempre «2026». En Go el formato de fecha se escribe con la fecha de referencia **02/01/2006**; cualquier otro año se toma como texto. Se corrigió a `"02/01/2006"`.

### E2 · Condición de carrera (experimento deliberado)
**Cómo se encontró.** Se hizo una copia del servicio *sin* candados y se ejecutaron las pruebas de concurrencia (evidencia: `docs/evidencias/experimento_sin_mutex.txt`).

- Con `go test -race`: aparece `WARNING: DATA RACE` y la prueba falla.
- Sin `-race`: en 2 de 5 ejecuciones aparecieron **ids duplicados** (dos socios con el mismo número). Es intermitente, y por eso mismo peligroso: un error que «a veces» ocurre pasaría desapercibido en una demostración.

**Causa.** Cada petición HTTP corre en su propia goroutine y todas modificaban a la vez los mismos mapas y contadores.

**Corrección.** Un único `sync.RWMutex` en `gimnasio.Servicio`: las escrituras toman `Lock` y las lecturas `RLock`. Los DTO son copias, de modo que ningún manejador toca datos compartidos fuera del candado. Con el candado, las 6 pruebas de concurrencia pasan, también repetidas 30 veces seguidas con `-race`.

### E3–E6 · Sonda de entradas hostiles
Después de terminar los servicios se escribió una sonda que envía valores extremos al servidor real (evidencia: `docs/evidencias/robustez_antes_servidor.log` y `robustez_despues.txt`). Encontró cuatro fallos que las pruebas normales no cubrían, porque ningún usuario honesto escribe `9223372036854775807`:

| | Entrada | Antes | Después |
|---|---|---|---|
| E3 | `periodos=9223372036854775807` | 200, total sin sentido, descuento no aplicado | 400 `{"error":"periodos inválido: debe estar entre 1 y 120","campo":"periodos"}` |
| E4 | dos pagos de 1,7e308 y consulta de ingresos | pagos 201; ingresos **200 con cuerpo vacío** | pagos 400 con `campo: monto`; ingresos 200 `{"total":0,"por_metodo":{}}` |
| E5 | plan con precio 1e300 / duración `MaxInt64` | 201 | 400 con `campo: precio` |
| E6 | clase con cupo `MaxInt64` | 201 | 400 con `campo: cupo` |

**Lecciones.**
1. Validar el *rango* y no solo el signo. Los validadores usan `!(valor >= min && valor <= max)`, que también rechaza `NaN` e infinitos (comparados con `<` pasarían).
2. El servidor nunca debe decir «éxito» sin entregar el cuerpo: `responder` serializa primero y, si falla, devuelve un 500 en JSON.
3. Los límites son constantes con nombre en el paquete `validacion` (`PrecioMaximo`, `MontoMaximoPago`, `DuracionMaximaDias`, `CupoMaximoClase`, `PeriodosMaximosCotizacion`).

## Errores de mis propias pruebas (no del producto)

Al escribir las pruebas, algunas expectativas estaban equivocadas y se corrigieron:

- **Comisión de transferencia.** Se esperaba un porcentaje (0,15 / 10,05) pero la transferencia cobra un monto **fijo de $0,50**. Se corrigieron los totales esperados (30,50; 162,25; 182,25; 10,50) y no el código, porque el código seguía la regla de negocio.
- **Entrada a las 09:00 con membresía contratada a las 10:00.** El servidor respondió 403 y era lo correcto: la membresía comienza en el instante de la contratación. Las pruebas usan horas posteriores. Se documentó como **decisión de diseño** (README, «Formatos de fecha»).

## Cómo reproducir

```bash
go test -race -count=1 -run Robustez ./internal/api     # E3–E6
go test -race -count=30 -run Concurrencia ./internal/api # E2, 30 repeticiones
```
