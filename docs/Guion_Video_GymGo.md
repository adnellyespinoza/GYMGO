# Guion del video · GymGo (servicios web)

**Duración sugerida:** 12–15 min · **Autor:** Adnelly Espinoza · Grabe la pantalla con voz (OBS, Xbox Game Bar con `Win+G`, o Zoom grabándose a sí misma).

**Antes de grabar** (2 terminales abiertas en la carpeta del proyecto + VS Code con `docs/api.http`):
1. Terminal 1: `go run .` (déjelo corriendo).
2. VS Code con la extensión **REST Client** instalada, archivo `docs/api.http` abierto.
3. La presentación `docs/Presentacion_GymGo.pptx` abierta.
4. Cierre notificaciones y tenga la cámara/voz probada.

---

## PARTE 1 · Presentación (≈ 4 min) — con `Presentacion_GymGo.pptx`
Cada diapositiva trae sus **notas del orador** (en PowerPoint: vista *Notas*). Resumen:

| Diapositiva | Qué decir |
|---|---|
| 1 Portada | «Hola, soy Adnelly Espinoza. Les presento GymGo, un sistema de gestión de gimnasio hecho en Go, ahora como servidor web con JSON.» |
| 2 Problema | Un gimnasio necesita saber quién es socio, hasta cuándo paga, quién reservó, quién entró y cuánto ingresó. Etapas 1 → 2 → 3. |
| 3 Por qué 28 funcionalidades | Siguen el ciclo de vida del socio. Cada servicio responde una pregunta real. El mínimo eran 8. |
| 4 Decisión: POO + JSON | `encoding/json` no ve campos privados → DTO con etiquetas json; la entidad sigue encapsulada. |
| 5 Decisión: concurrencia | Un `RWMutex` en la fachada; por qué no uno por módulo (deadlock); `-race` lo demuestra. |
| 6 Decisión: interfaces y errores | Descuento y MetodoPago; errores → 400/403/404/409. |
| 7 Diagrama de clases | Capas api → gimnasio → dominio; relaciones principales. |
| 8 Pruebas | 95 pruebas, 93,6 %, escenarios A1–A7, concurrencia. |
| 9 Errores corregidos | Carrera de datos, desbordamiento de periodos, +Inf con respuesta vacía, límites. |
| 10 Conclusiones | Aprendí: la concurrencia se demuestra; validar rangos. Dificultad: granularidad del candado. Mejoras: base de datos, autenticación, paginación. |

> Las conclusiones (aprendizajes, dificultades, mejoras) **deben decirse** en la diapositiva 10: es un requisito del profesor.

---

## PARTE 2 · Demostración de todos los servicios y casos de prueba (≈ 6 min)

**En VS Code, `docs/api.http`**: pulse *Send Request* sobre cada bloque y señale el código de la respuesta (el título de cada petición dice el código esperado).

1. **Salud e índice:** `GET /salud`, `GET /`. «El servidor responde y lista sus servicios.»
2. **Socios:** crear (201) → consultar → listar → actualizar → **cédula repetida (409)** → **cédula inválida (400, con `campo`)** → dar de baja → listar con `estado=todos` → reactivar.
3. **Planes:** crear, listar, **cotización** con descuento (muestre el polimorfismo: cambie `descuento=` entre ninguno, permanencia y promocional).
4. **Membresías:** asignar, consultar (días restantes), renovar.
5. **Clases:** crear, listar, reservar, **cupo agotado (409)**, cancelar.
6. **Asistencia:** entrada, **entrada sin membresía (403)**, salida, historial, presentes.
7. **Pagos:** métodos, pago con tarjeta (comisión 3,5 %), consultar, comprobante, pagos del socio, **reporte de ingresos**.
8. **Casos de error:** 404 de un id inexistente, JSON mal formado (400).

**Casos de prueba automáticos** — en la terminal 2:

```
go test -v -run Aceptacion ./internal/api
```
«Estos son los 7 escenarios de aceptación escritos como pasos de usuario: crear un socio y luego consultarlo, clase llena y cancelación, etc.» Muestre que todos dicen `PASS`.

```
go test -cover ./...
```
Muestre los 8 paquetes `ok` y la cobertura.

---

## PARTE 3 · Concurrencia: varias peticiones simultáneas (≈ 3 min)

1. Con el servidor aún en la terminal 1, en la terminal 2:
   ```
   go run ./cmd/carga
   ```
   Explique mientras corre: «Esta herramienta lanza decenas de peticiones **a la vez**: 60 altas de socios, reservas simultáneas sobre un cupo limitado, 100 pagos de $10.» Señale las líneas `[OK   ]`: ids sin repetir, cupo sin sobreventa, ingresos exactos, cédula repetida aceptada una sola vez.
2. Pruebas con el detector de carreras:
   ```
   go test -race -run Concurrencia -v ./internal/api
   ```
   «`-race` vigila si dos goroutines tocan el mismo dato sin candado: no reporta nada.» (Si en su Windows no tiene gcc y `-race` no funciona, ejecute sin `-race` y diga que se ejecutó con `-race` en el entorno de desarrollo; la evidencia está en `docs/evidencias/`.)
3. Muestre `docs/evidencias/experimento_sin_mutex.txt`: «Sin el candado, `-race` muestra `DATA RACE` y los ids se duplican. Con el `RWMutex` esto desaparece.»
4. Cierre: «Gracias. El código, el informe y este video están en mi repositorio de GitHub.»

---

## Lista de verificación antes de subir
- [ ] Se ven las 3 partes: presentación, demostración, concurrencia.
- [ ] Se dijeron las conclusiones (aprendizajes, dificultades, mejoras).
- [ ] Se mostraron los códigos 201, 400, 403, 404 y 409.
- [ ] El audio se oye bien y la letra del terminal es legible (aumente el zoom con `Ctrl +`).
- [ ] Enlace del video agregado al README del repositorio.
