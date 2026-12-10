package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"gymgo/internal/gimnasio"
)

// Escenarios de aceptación: cada prueba cuenta una historia completa desde el
// punto de vista de quien usa el sistema, paso a paso, usando solo la API.
// Cada uno aparece descrito en el informe (sección de pruebas).

// Escenario A1: «Crear un socio y luego consultarlo».
func TestAceptacion_A1_CrearUnSocioYConsultarlo(t *testing.T) {
	c := nuevoCliente(t)

	// 1. El recepcionista registra a Ana Pérez.
	var creado gimnasio.SocioDTO
	c.exigir(http.StatusCreated, "POST", "/socios", map[string]string{
		"nombre": "Ana Pérez", "cedula": "1710034065", "correo": "ana@correo.com",
	}, &creado)

	// 2. Consulta al socio con el id que recibió.
	var consultado gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", fmt.Sprintf("/socios/%d", creado.ID), nil, &consultado)

	// 3. Los datos consultados son los mismos que se registraron.
	if consultado != creado {
		t.Errorf("lo consultado difiere de lo creado:\n creado     %+v\n consultado %+v", creado, consultado)
	}
	if consultado.Nombre != "Ana Pérez" || consultado.Correo != "ana@correo.com" || !consultado.Activo {
		t.Errorf("datos inesperados: %+v", consultado)
	}
}

// Escenario A2: «Un socio nuevo se inscribe, paga, reserva una clase y entra
// al gimnasio; al final el administrador ve el ingreso».
func TestAceptacion_A2_RecorridoCompletoDeUnSocioNuevo(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)

	// 1. Se registra el socio.
	socio := c.crearSocio(1)

	// 2. Consulta cuánto costaría el plan mensual por 6 meses con descuento.
	var cotizacion gimnasio.CotizacionDTO
	c.exigir(http.StatusOK, "GET", "/planes/mensual/cotizacion?periodos=6&descuento=permanencia", nil, &cotizacion)
	if cotizacion.Total != 162 {
		t.Fatalf("cotización = %v, se esperaba 162", cotizacion.Total)
	}

	// 3. Contrata el plan mensual y paga el primer mes con tarjeta.
	c.asignarMensual(socio.ID)
	var pago gimnasio.PagoDTO
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": socio.ID, "monto": 30, "metodo": "tarjeta"}, &pago)
	if pago.Total != 31.05 {
		t.Fatalf("total del pago = %v, se esperaba 31.05", pago.Total)
	}

	// 4. Se programa una clase de spinning y el socio reserva un cupo.
	clase := c.crearClase("Spinning", 10, "2026-12-09T18:00:00Z")
	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/clases/%d/reservas", clase.ID), map[string]int{"socio_id": socio.ID}, nil)

	// 5. Llega al gimnasio, entrena y se va.
	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/socios/%d/entrada", socio.ID), nil, nil)
	var presentes gimnasio.PresentesDTO
	c.exigir(http.StatusOK, "GET", "/asistencia/presentes", nil, &presentes)
	if presentes.Presentes != 1 {
		t.Errorf("debe haber 1 socio dentro, hay %d", presentes.Presentes)
	}
	c.exigir(http.StatusOK, "POST", fmt.Sprintf("/socios/%d/salida", socio.ID), nil, nil)

	// 6. El comprobante, la clase y el reporte reflejan todo lo anterior.
	var comprobante gimnasio.ComprobanteDTO
	c.exigir(http.StatusOK, "GET", fmt.Sprintf("/pagos/%d/comprobante", pago.ID), nil, &comprobante)
	if !strings.Contains(comprobante.Texto, "Socio Numero 1") {
		t.Errorf("el comprobante debe nombrar al socio:\n%s", comprobante.Texto)
	}
	var claseFinal gimnasio.ClaseDTO
	c.exigir(http.StatusOK, "GET", fmt.Sprintf("/clases/%d", clase.ID), nil, &claseFinal)
	if len(claseFinal.Inscritos) != 1 || claseFinal.Inscritos[0] != socio.ID {
		t.Errorf("inscritos = %v", claseFinal.Inscritos)
	}
	var ingresos gimnasio.IngresosDTO
	c.exigir(http.StatusOK, "GET", "/reportes/ingresos?desde=2026-12-08&hasta=2026-12-08", nil, &ingresos)
	if ingresos.Total != 31.05 || ingresos.PorMetodo["tarjeta"] != 31.05 {
		t.Errorf("ingresos = %+v", ingresos)
	}
}

// Escenario A3: «Un socio sin membresía no puede reservar ni entrar; cuando la
// contrata, sí».
func TestAceptacion_A3_SinMembresiaNoSePuedeUsarElGimnasio(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	socio := c.crearSocio(1)
	clase := c.crearClase("Yoga", 5, "2026-12-09T18:00:00Z")
	rutaReserva := fmt.Sprintf("/clases/%d/reservas", clase.ID)
	rutaEntrada := fmt.Sprintf("/socios/%d/entrada", socio.ID)

	// 1. Sin membresía, ni reservar ni entrar.
	c.error("POST", rutaReserva, map[string]int{"socio_id": socio.ID}, http.StatusForbidden)
	c.error("POST", rutaEntrada, nil, http.StatusForbidden)

	// 2. Contrata el plan.
	c.asignarMensual(socio.ID)

	// 3. Ahora sí puede.
	c.exigir(http.StatusCreated, "POST", rutaReserva, map[string]int{"socio_id": socio.ID}, nil)
	c.exigir(http.StatusCreated, "POST", rutaEntrada, nil, nil)
}

// Escenario A4: «Una clase llena rechaza a otro socio, y vuelve a tener cupo
// cuando alguien cancela».
func TestAceptacion_A4_ClaseLlenaYCancelacion(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	clase := c.crearClase("Spinning", 2, "2026-12-09T18:00:00Z")
	ruta := fmt.Sprintf("/clases/%d/reservas", clase.ID)
	a, b, tercero := c.socioConMembresia(1), c.socioConMembresia(2), c.socioConMembresia(3)

	// 1. Dos socios ocupan los dos cupos.
	c.exigir(http.StatusCreated, "POST", ruta, map[string]int{"socio_id": a.ID}, nil)
	c.exigir(http.StatusCreated, "POST", ruta, map[string]int{"socio_id": b.ID}, nil)

	// 2. Un tercero es rechazado porque no hay cupo.
	c.error("POST", ruta, map[string]int{"socio_id": tercero.ID}, http.StatusConflict)

	// 3. El primero cancela y el tercero ocupa su lugar.
	c.exigir(http.StatusOK, "DELETE", fmt.Sprintf("%s/%d", ruta, a.ID), nil, nil)
	c.exigir(http.StatusCreated, "POST", ruta, map[string]int{"socio_id": tercero.ID}, nil)

	// 4. La clase queda llena con quienes reservaron, en orden de llegada.
	var final gimnasio.ClaseDTO
	c.exigir(http.StatusOK, "GET", fmt.Sprintf("/clases/%d", clase.ID), nil, &final)
	if final.CuposDisponibles != 0 || len(final.Inscritos) != 2 || final.Inscritos[0] != b.ID || final.Inscritos[1] != tercero.ID {
		t.Errorf("clase final inesperada: %+v", final)
	}
}

// Escenario A5: «Un socio dado de baja no puede entrar ni pagar, conserva su
// historial, y al reactivarse vuelve a entrar».
func TestAceptacion_A5_BajaConservaElHistorialYSePuedeReactivar(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	socio := c.socioConMembresia(1)
	id := socio.ID

	// 1. El socio paga y entrena una vez.
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": id, "monto": 30, "metodo": "efectivo"}, nil)
	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/socios/%d/entrada", id), nil, nil)
	c.exigir(http.StatusOK, "POST", fmt.Sprintf("/socios/%d/salida", id), nil, nil)

	// 2. Se da de baja.
	c.exigir(http.StatusOK, "DELETE", fmt.Sprintf("/socios/%d", id), nil, nil)

	// 3. Dado de baja no puede entrar ni pagar.
	c.error("POST", fmt.Sprintf("/socios/%d/entrada", id), nil, http.StatusForbidden)
	c.error("POST", "/pagos", map[string]any{"socio_id": id, "monto": 30, "metodo": "efectivo"}, http.StatusConflict)

	// 4. Su historial sigue ahí: el pago y la asistencia no se borraron.
	var pagos []gimnasio.PagoDTO
	c.exigir(http.StatusOK, "GET", fmt.Sprintf("/socios/%d/pagos", id), nil, &pagos)
	var asistencia gimnasio.AsistenciaDTO
	c.exigir(http.StatusOK, "GET", fmt.Sprintf("/socios/%d/asistencias", id), nil, &asistencia)
	if len(pagos) != 1 || asistencia.Total != 1 {
		t.Errorf("el historial debía conservarse: pagos=%d asistencias=%d", len(pagos), asistencia.Total)
	}

	// 5. No aparece en la lista de activos, pero sí en la de todos.
	var activos, todos []gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", "/socios", nil, &activos)
	c.exigir(http.StatusOK, "GET", "/socios?estado=todos", nil, &todos)
	if len(activos) != 0 || len(todos) != 1 {
		t.Errorf("activos=%d todos=%d", len(activos), len(todos))
	}

	// 6. Al reactivarse, su membresía vigente le permite entrar otra vez.
	c.exigir(http.StatusOK, "POST", fmt.Sprintf("/socios/%d/reactivar", id), nil, nil)
	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/socios/%d/entrada", id), nil, nil)
}

// Escenario A6: «Una membresía vence y el socio la renueva».
func TestAceptacion_A6_RenovarUnaMembresiaVencida(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	socio := c.crearSocio(1)
	rutaEntrada := fmt.Sprintf("/socios/%d/entrada", socio.ID)

	// 1. Contrató el plan en octubre: ya venció.
	var membresia gimnasio.MembresiaDTO
	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/socios/%d/membresia", socio.ID), map[string]string{"plan": "mensual", "inicio": "2026-10-01"}, &membresia)
	if membresia.Vigente {
		t.Fatal("la membresía de octubre debe estar vencida")
	}

	// 2. Con la membresía vencida no puede entrar.
	c.error("POST", rutaEntrada, nil, http.StatusForbidden)

	// 3. La renueva (y paga) y vuelve a poder entrar.
	c.exigir(http.StatusOK, "POST", fmt.Sprintf("/socios/%d/membresia/renovar", socio.ID), nil, &membresia)
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": socio.ID, "monto": 30, "metodo": "efectivo"}, nil)
	if !membresia.Vigente || membresia.DiasRestantes != 30 {
		t.Errorf("tras renovar: %+v", membresia)
	}
	c.exigir(http.StatusCreated, "POST", rutaEntrada, nil, nil)
}

// Escenario A7: «Los datos inválidos reciben mensajes claros y no dejan
// rastro en el sistema».
func TestAceptacion_A7_DatosInvalidosNoDejanRastro(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)

	// 1. Intenta registrar un socio con cédula y correo inválidos.
	err := c.error("POST", "/socios", map[string]string{"nombre": "Pedro Ruiz", "cedula": "123", "correo": "pedro"}, http.StatusBadRequest)
	if err.Campo != "cédula" || !strings.Contains(err.Error, "10 dígitos") {
		t.Errorf("el mensaje debe explicar el problema: %+v", err)
	}

	// 2. Corrige la cédula pero deja el correo mal: el sistema señala ahora el correo.
	err = c.error("POST", "/socios", map[string]string{"nombre": "Pedro Ruiz", "cedula": "1710034065", "correo": "pedro"}, http.StatusBadRequest)
	if err.Campo != "correo" {
		t.Errorf("campo = %q, se esperaba correo", err.Campo)
	}

	// 3. Ninguno de los intentos creó un socio ni gastó un número de id.
	var lista []gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", "/socios?estado=todos", nil, &lista)
	if len(lista) != 0 {
		t.Fatalf("no debía existir ningún socio, hay %d", len(lista))
	}

	// 4. Con datos correctos el primer socio recibe el id 1.
	var socio gimnasio.SocioDTO
	c.exigir(http.StatusCreated, "POST", "/socios", map[string]string{"nombre": "Pedro Ruiz", "cedula": "1710034065", "correo": "pedro@correo.com"}, &socio)
	if socio.ID != 1 {
		t.Errorf("id = %d, se esperaba 1", socio.ID)
	}
}
