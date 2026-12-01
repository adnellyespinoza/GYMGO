# GymGo — Sistema de gestión de gimnasio

Proyecto de **Programación Orientada a Objetos (Go)** · UIDE · 2026
Autor: Adnelly Espinoza · Trabajo individual

GymGo gestiona la información de un gimnasio: socios, planes y membresías, clases grupales, asistencia y pagos.

| Etapa | Qué contiene | Estado |
|---|---|---|
| Aprendizaje Autónomo 1 | Planeación: objetivo, alcance, módulos y paquetes (funciones sueltas) | Entregada |
| **Aprendizaje Autónomo 2** | **Desarrollo con structs, métodos, encapsulación, errores e interfaces** | **Este repositorio** |
| Evaluación en contacto con el docente | Aplicación web con al menos 8 servicios | Pendiente |

## Objetivo y alcance

**Objetivo.** Centralizar el control de un gimnasio pequeño o mediano: saber quién es socio, hasta cuándo tiene vigente su membresía, a qué clases está inscrito, cuándo asistió y cuánto dinero ingresó.

**Qué hace:** registrar, consultar, actualizar y dar de baja socios · crear planes, asignar y renovar membresías y cotizar con descuentos · programar clases y gestionar reservas con cupo · registrar entradas y salidas · registrar pagos con comisión según el método, consultar historiales y generar comprobantes e ingresos.

**Qué no hace (todavía):** no guarda datos en disco (todo vive en memoria mientras corre el programa) y no tiene interfaz gráfica ni web; eso corresponde a la evaluación final.

## Cómo ejecutarlo

Requiere Go 1.21 o superior.

```bash
go build ./...        # compila todo
go vet ./...          # revisión estática
go test ./...         # pruebas de todos los paquetes
go run .              # demostración de todas las funcionalidades
```

## Estructura del proyecto

```
gymgo/
├── go.mod
├── main.go                      # arma el sistema y demuestra las funcionalidades
├── README.md
└── internal/
    ├── validacion/              # reglas de validación y el error tipado ErrorCampo
    ├── socios/                  # Socio, Registro
    ├── membresias/              # Plan, Membresia, Gestor, interfaz Descuento (3 tipos)
    ├── clases/                  # Clase, Agenda
    ├── asistencia/              # Visita, Control
    └── pagos/                   # Pago, Caja, interfaz MetodoPago (3 tipos)
```

Solo se usa la biblioteca estándar de Go; no hay paquetes de terceros.

---

# Decisiones de diseño

## 1. De funciones sueltas a structs con métodos

En la Etapa 1 cada módulo era un conjunto de funciones con mapas paralelos (`nombres`, `cedulas`, `correos`… indexados por id). Eso tenía dos problemas: los datos de una misma persona estaban repartidos en varios mapas y nada impedía modificarlos sin validar. Ahora cada concepto del gimnasio es un **struct** con su constructor `NewX` y sus métodos, y las funciones de la Etapa 1 pasaron a ser métodos.

| Entidad (struct) | Paquete | Qué representa | Constructor |
|---|---|---|---|
| `Socio` | socios | Una persona inscrita | `NewSocio` |
| `Registro` | socios | Colección de socios | `NewRegistro` |
| `Plan` | membresias | Tipo de membresía a la venta | `NewPlan` |
| `Membresia` | membresias | Plan contratado por un socio y su periodo | `NewMembresia` |
| `Gestor` | membresias | Catálogo de planes y membresías de los socios | `NewGestor` |
| `Clase` | clases | Sesión grupal con cupo | `NewClase` |
| `Agenda` | clases | Colección de clases y reservas | `NewAgenda` |
| `Visita` | asistencia | Una ida al gimnasio (entrada y salida) | `newVisita` (privado) |
| `Control` | asistencia | Registro de entradas y salidas | `NewControl` |
| `Pago` | pagos | Un cobro ya registrado | `newPago` (privado) |
| `Caja` | pagos | Registro de cobros e ingresos | `NewCaja` |

**Por qué estas entidades.** Hay dos tipos de struct: las *entidades* (`Socio`, `Plan`, `Clase`, `Pago`…), que modelan cosas del gimnasio, y los *contenedores* (`Registro`, `Gestor`, `Agenda`, `Control`, `Caja`), que las guardan y aplican las reglas que involucran a varias (por ejemplo, reservar una clase exige que el socio tenga membresía vigente). Separarlas evita que `Socio` tenga que conocer las reglas de las clases o de los pagos: cada struct hace una sola cosa.

**Constructores privados.** `Visita` y `Pago` se crean con `newVisita` y `newPago` (minúscula) porque solo deben nacer a través de `Control.RegistrarEntrada` y `Caja.Registrar`, que son quienes verifican las reglas. Así es imposible fabricar desde fuera una visita o un pago que se salte la validación.

## 2. Receptor de valor o de puntero

| Tipo | Receptor | Razón |
|---|---|---|
| `Plan` | **valor** (`func (p Plan)`) | Es pequeño e **inmutable**: una vez creado nunca cambia. Copiarlo es barato y nadie puede alterarlo por error. `NewPlan` devuelve un `Plan`, no un puntero. |
| `Socio`, `Clase`, `Membresia`, `Visita`, `Pago` | **puntero** (`func (s *Socio)`) | Los setters y métodos como `DarDeBaja`, `Reservar` o `Renovar` modifican el struct, y con receptor de valor modificarían una copia. Por consistencia, **todos** sus métodos (también los getters) usan puntero: mezclar receptores en un mismo tipo es mala práctica en Go. |
| `Registro`, `Gestor`, `Agenda`, `Control`, `Caja` | **puntero** | Guardan mapas y slices que cambian, y son objetos únicos que se comparten; no tiene sentido copiarlos. |
| `Efectivo`, `Tarjeta`, `Transferencia`, `SinDescuento`… | **valor** | Son tipos pequeños sin estado mutable; se usan como valores dentro de interfaces. |

## 3. Slice o map

| Dato | Estructura | Por qué |
|---|---|---|
| Socios por id (`Registro.socios`) | `map[int]*Socio` | Se busca por id en cada operación de todos los módulos. El mapa lo hace de forma directa. |
| Cédulas (`Registro.idPorCedula`) | `map[string]int` | Detectar una cédula repetida al registrar debe ser inmediato, sin recorrer todos los socios. |
| Lista de socios activos | `[]*Socio` ordenado | El orden importa al mostrarla. Los mapas no tienen orden, así que se arma un slice y se ordena por id. |
| Planes (`Gestor.planes`) | `map[string]Plan` | Se buscan por nombre al vender un plan. |
| Membresía por socio | `map[int]*Membresia` | Un socio tiene una sola membresía a la vez y se consulta en cada entrada al gimnasio. |
| Inscritos de una clase (`Clase.inscritos`) | `[]int` | Importa el **orden de inscripción** (quién reservó primero) y son pocas personas por clase, así que recorrerlo cuesta casi nada. |
| Clases (`Agenda.clases`) | `map[int]*Clase` | Se consultan por id en cada reserva. `Listar` devuelve un slice ordenado por horario. |
| Visitas abiertas (`Control.abiertas`) | `map[int]*Visita` | Responde en un paso «¿quién está dentro ahora?» y garantiza que un socio no tenga dos entradas abiertas. |
| Historial de visitas | `map[int][]*Visita` | Un slice por socio, en el orden en que ocurrieron. |
| Pagos (`Caja.pagos`) | `[]*Pago` | Orden cronológico de registro. Como el número de pago es posición + 1, buscar un pago es `pagos[id-1]` sin necesitar un mapa. |
| Pagos por socio | `map[int][]*Pago` | Índice para consultar el historial de un socio sin recorrer todos los pagos. |
| Ingresos por método | `map[string]float64` | La clave es un texto y no importa el orden. |

**Regla que se siguió:** *slice* cuando importa el orden, *map* cuando se busca por clave. Cuando hacen falta las dos cosas (por ejemplo, listar socios en orden) se guarda en un mapa y se construye un slice ordenado al momento de listar.

## 4. Encapsulación

- **Campos privados (minúscula).** Todos los campos de todos los structs son privados. Desde otro paquete es imposible, por ejemplo, escribir `socio.correo = "x"`; el código ni siquiera compila.
- **Acceso al estilo Go.** Los getters se llaman igual que el campo, sin prefijo `Get` (`socio.Nombre()`, `clase.CupoMaximo()`), y los setters llevan `Set` (`socio.SetCorreo(...)`).
- **Los setters validan y usan receptor puntero.** Si el dato es inválido devuelven un error **y el objeto queda como estaba**. Está probado en `TestSettersValidanYNoCambianSiFallan`.
- **Campos sin setter a propósito.** La cédula de un socio, el precio de un plan o un pago registrado no se pueden cambiar después de creados: identifican a la persona o son hechos contables.
- **Los slices internos no se exponen.** `Clase.Inscritos()`, `Control.Historial()` y `Caja.PagosDeSocio()` devuelven una **copia**. Si devolvieran el slice interno, quien lo reciba podría modificarlo y saltarse las reglas de `Reservar` o `Registrar`. Hay pruebas que comprueban que modificar la copia no afecta al original.
- **Exportar lo mínimo.** Solo tienen mayúscula los tipos, constructores y métodos que otros paquetes necesitan; todo lo demás (`newVisita`, `redondear`, `errCampo`…) queda privado.

## 5. Manejo de errores

- **Toda función que puede fallar devuelve `error`**, y quien la llama lo revisa. No se usa `panic` en los módulos. Únicamente `main.go` usa un ayudante `debe(...)` que detiene la demostración si algo falla; está documentado y es solo para el ejemplo.
- **Errores centinela** (variables como `socios.ErrNoEncontrado`, `clases.ErrCupoAgotado`, `pagos.ErrMetodoInvalido`) para las reglas de negocio. Se comparan con `errors.Is`.
- **Un error tipado**, `validacion.ErrorCampo{Campo, Motivo}`, para los datos inválidos. Se recupera con `errors.As` y permite saber qué campo falló, algo que la aplicación web necesitará en la Etapa 3 para marcar el campo del formulario.
- **Envolver con contexto** usando `fmt.Errorf("...: %w", err)`. Cada capa agrega dónde ocurrió el problema sin perder el error original, por lo que `errors.Is` sigue funcionando:
  `reservar "Spinning" para el socio 3: la clase no tiene cupos disponibles`.
- **Sin estados a medias.** Si una operación falla, no deja efectos: un alta fallida no consume un id, un pago fallido no consume número, una salida con hora anterior a la entrada deja la visita abierta.

## 6. Interfaces

Hay **dos interfaces de comportamiento**, cada una con **tres implementaciones**, usadas de forma polimórfica, y **tres interfaces mínimas de dependencia**.

### 6.1 `pagos.MetodoPago` — Efectivo, Tarjeta, Transferencia

```go
type MetodoPago interface {
    Nombre() string
    Comision(monto float64) float64
}
```

| Tipo | Comisión |
|---|---|
| `Efectivo` | $0 |
| `Tarjeta` | un porcentaje del monto (ejemplo 3,5 %) |
| `Transferencia` | un valor fijo por operación |

**Uso polimórfico.** `Caja.Registrar(idSocio, monto, metodo MetodoPago, fecha)` recibe cualquier método y llama a `metodo.Comision(monto)` sin saber cuál es. Para aceptar una billetera digital basta crear un tipo nuevo con esos dos métodos; `Caja` no se modifica. En `main.go` los tres métodos viven en un `[]pagos.MetodoPago` que se recorre con un solo `for`.

### 6.2 `membresias.Descuento` — SinDescuento, DescuentoPorPermanencia, DescuentoPromocional

```go
type Descuento interface {
    Nombre() string
    Aplicar(total float64, meses int) float64
}
```

`Plan.Cotizar(periodos, descuento)` calcula el precio aplicando la política que reciba: ninguna, 5/10/15 % según los meses pagados por adelantado, o un porcentaje fijo (estudiantes, campañas). Cuando se pasa `nil`, se asume sin descuento.

### 6.3 Interfaces mínimas de dependencia

Los módulos dependen unos de otros **a través de interfaces de uno o dos métodos definidas del lado de quien las usa**, no de los tipos concretos:

| Interfaz | Definida en | La cumple | Para qué |
|---|---|---|---|
| `ConsultaSocios` (`EstaActivo`) | membresias | `socios.Registro` | El gestor solo necesita saber si un socio está activo |
| `ValidadorMembresia` (`Vigente`) | clases y asistencia | `membresias.Gestor` | Reservar y entrar exigen membresía vigente |
| `BuscadorSocios` (`Buscar`) | pagos | `socios.Registro` | Cobrar y emitir comprobantes |

En Go las interfaces se cumplen de forma **implícita**: `Registro` nunca declara que implementa `ConsultaSocios`. Esto reduce el acoplamiento y permite probar cada módulo aislado con un falso de pocas líneas (ver `sociosFalsos` en `membresias_test.go`).

## 7. Comentarios y documentación

- Cada tipo, función y método **exportado** tiene un comentario `// Nombre ...` (el formato que usa `go doc`) y cada paquete tiene su comentario `// Package ...`.
- Las partes complejas explican el **porqué**, no el qué. Ejemplos: la validación de cédula (algoritmo módulo 10), por qué `Renovar` cuenta desde hoy si la membresía ya venció, por qué la reserva comprueba la membresía **el día de la clase** y no hoy, y por qué se devuelven copias de los slices.

## 8. Reglas de negocio implementadas

| Regla | Dónde |
|---|---|
| La cédula debe ser ecuatoriana válida y no repetirse | `validacion.ValidarCedula`, `Registro.Registrar` |
| Solo socios activos reciben membresía o pagan | `Gestor.Asignar`, `Caja.Registrar` |
| Entrar o reservar exige membresía vigente (en la fecha de la clase, para reservas) | `Control.RegistrarEntrada`, `Agenda.Reservar` |
| Una clase no admite más reservas que su cupo ni la misma persona dos veces | `Clase.Reservar` |
| No se puede reducir el cupo por debajo de los inscritos | `Clase.SetCupo` |
| Un socio no puede entrar dos veces sin salir | `Control.RegistrarEntrada` |
| Descuento por permanencia: 5 % (3 meses), 10 % (6), 15 % (12) | `DescuentoPorPermanencia` |
| El socio paga monto + comisión del método | `Pago.Total` |
| Dar de baja no borra el historial | `Socio.DarDeBaja` |

## 9. Pruebas

Cada paquete tiene pruebas unitarias (`go test ./...`) que cubren los casos válidos, cada error del módulo, la encapsulación (las copias de slices) y el polimorfismo con tablas que recorren varias implementaciones de la misma interfaz. Se ejecutan también con `go test -race ./...`.

## 10. Funcionalidades disponibles (base para la Etapa 3)

Cada una será un servicio de la aplicación web:

1. Registrar socio · 2. Consultar y actualizar socio · 3. Dar de baja / reactivar socio · 4. Crear y listar planes · 5. Cotizar un plan con descuento · 6. Asignar y renovar membresía · 7. Crear clase y reservar / cancelar cupo · 8. Registrar entrada y salida · 9. Registrar pago y generar comprobante · 10. Consultar ingresos por periodo y por método.

## Diferencias con la Etapa 1

| Etapa 1 | Etapa 2 |
|---|---|
| Funciones sueltas con mapas paralelos | Structs con constructores y métodos |
| Variables de paquete globales | El estado vive dentro de cada contenedor (`Registro`, `Gestor`…): se pueden crear varios y probar por separado |
| `errors.New` sin estructura | Errores centinela, `ErrorCampo` tipado y envoltura con `%w` |
| Métodos de pago como texto validado con un `map` | Interfaz `MetodoPago` con tres tipos |
| Descuento como un `switch` fijo | Interfaz `Descuento` con tres tipos |
| Pruebas solo de `validacion` | Pruebas en los 6 paquetes |
