package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"gymgo/internal/gimnasio"
)

// Pruebas de cada servicio web con net/http/httptest. Cada prueba revisa el
// caso exitoso y los errores que el servicio debe responder.

func TestIndiceListaLosServicios(t *testing.T) {
	c := nuevoCliente(t)
	var indice struct {
		Sistema   string `json:"sistema"`
		Servicios []struct {
			Ruta        string `json:"ruta"`
			Descripcion string `json:"descripcion"`
		} `json:"servicios"`
	}
	c.exigir(http.StatusOK, "GET", "/", nil, &indice)

	if indice.Sistema != "GymGo" {
		t.Errorf("sistema = %q", indice.Sistema)
	}
	if len(indice.Servicios) < 8 {
		t.Errorf("la consigna pide al menos 8 servicios, hay %d", len(indice.Servicios))
	}
	encontrado := false
	for _, s := range indice.Servicios {
		if s.Ruta == "POST /socios" && s.Descripcion != "" {
			encontrado = true
		}
	}
	if !encontrado {
		t.Error("el índice debe incluir POST /socios con su descripción")
	}
}

func TestSalud(t *testing.T) {
	c := nuevoCliente(t)
	var cuerpo map[string]string
	c.exigir(http.StatusOK, "GET", "/salud", nil, &cuerpo)
	if cuerpo["estado"] != "activo" {
		t.Errorf("cuerpo = %v", cuerpo)
	}
}

func TestRespuestasSiempreSonJSON(t *testing.T) {
	c := nuevoCliente(t)
	casos := []struct{ metodo, ruta string }{
		{"GET", "/salud"},
		{"GET", "/socios/99"},
		{"GET", "/no-existe"},
		{"DELETE", "/socios"}, // método no previsto para esa ruta
		{"POST", "/socios"},   // sin cuerpo
	}
	for _, caso := range casos {
		respuesta := c.llamar(caso.metodo, caso.ruta, nil)
		tipo := respuesta.Header().Get("Content-Type")
		if !strings.HasPrefix(tipo, "application/json") {
			t.Errorf("%s %s: Content-Type = %q", caso.metodo, caso.ruta, tipo)
		}
	}
}

func TestRutaInexistenteYMetodoNoPermitido(t *testing.T) {
	c := nuevoCliente(t)
	c.error("GET", "/no-existe", nil, http.StatusNotFound)
	c.error("DELETE", "/socios", nil, http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// Socios
// ---------------------------------------------------------------------------

func TestSocios_CrearYConsultar(t *testing.T) {
	c := nuevoCliente(t)

	respuesta := c.llamar("POST", "/socios", map[string]string{
		"nombre": "  Ana Pérez ", "cedula": "1710034065", "correo": "ana@correo.com",
	})
	if respuesta.Code != http.StatusCreated {
		t.Fatalf("crear: código %d: %s", respuesta.Code, respuesta.Body.String())
	}
	if loc := respuesta.Header().Get("Location"); loc != "/socios/1" {
		t.Errorf("Location = %q, se esperaba /socios/1", loc)
	}

	var socio gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", "/socios/1", nil, &socio)
	if socio.ID != 1 || socio.Nombre != "Ana Pérez" || !socio.Activo || !socio.FechaAlta.Equal(ahoraFijo) {
		t.Errorf("socio inesperado: %+v", socio)
	}
}

func TestSocios_ErroresAlCrear(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)

	casos := []struct {
		nombre string
		cuerpo any
		codigo int
		campo  string
	}{
		{"cédula repetida", map[string]string{"nombre": "Otra Persona", "cedula": cedulaNumero(1), "correo": "o@correo.com"}, http.StatusConflict, ""},
		{"cédula inválida", map[string]string{"nombre": "Pedro Ruiz", "cedula": "1710034066", "correo": "p@correo.com"}, http.StatusBadRequest, "cédula"},
		{"correo inválido", map[string]string{"nombre": "Pedro Ruiz", "cedula": cedulaNumero(2), "correo": "sin-arroba"}, http.StatusBadRequest, "correo"},
		{"nombre corto", map[string]string{"nombre": "Al", "cedula": cedulaNumero(2), "correo": "a@correo.com"}, http.StatusBadRequest, "nombre"},
		{"JSON mal formado", `{"nombre": "Ana",`, http.StatusBadRequest, ""},
		{"cuerpo vacío", nil, http.StatusBadRequest, ""},
		{"campo desconocido", `{"nombre":"Ana Pérez","corrreo":"a@correo.com"}`, http.StatusBadRequest, ""},
		{"tipo incorrecto", `{"nombre":"Ana Pérez","cedula":1710034065,"correo":"a@correo.com"}`, http.StatusBadRequest, ""},
		{"dos objetos", `{"nombre":"Ana Pérez"}{"nombre":"Otro"}`, http.StatusBadRequest, ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			c.t = t
			err := c.error("POST", "/socios", caso.cuerpo, caso.codigo)
			if caso.campo != "" && err.Campo != caso.campo {
				t.Errorf("campo = %q, se esperaba %q (error: %s)", err.Campo, caso.campo, err.Error)
			}
		})
	}
	// Los intentos fallidos no deben haber creado socios: solo existe el primero.
	c.t = t
	var lista []gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", "/socios", nil, &lista)
	if len(lista) != 1 {
		t.Errorf("hay %d socios, se esperaba 1", len(lista))
	}
}

func TestSocios_CuerpoDemasiadoGrande(t *testing.T) {
	c := nuevoCliente(t)
	enorme := `{"nombre":"` + strings.Repeat("a", 2<<20) + `"}`
	err := c.error("POST", "/socios", enorme, http.StatusBadRequest)
	if !strings.Contains(err.Error, "límite") {
		t.Errorf("el mensaje debe mencionar el límite: %q", err.Error)
	}
}

func TestSocios_ConsultaInvalida(t *testing.T) {
	c := nuevoCliente(t)
	c.error("GET", "/socios/99", nil, http.StatusNotFound)
	c.error("GET", "/socios/abc", nil, http.StatusBadRequest)
	c.error("GET", "/socios/0", nil, http.StatusBadRequest)
	c.error("GET", "/socios/-3", nil, http.StatusBadRequest)
}

func TestSocios_Listar(t *testing.T) {
	c := nuevoCliente(t)
	for n := 1; n <= 3; n++ {
		c.crearSocio(n)
	}
	c.exigir(http.StatusOK, "DELETE", "/socios/2", nil, nil)

	var activos, todos []gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", "/socios", nil, &activos)
	c.exigir(http.StatusOK, "GET", "/socios?estado=todos", nil, &todos)
	if len(activos) != 2 || activos[0].ID != 1 || activos[1].ID != 3 {
		t.Errorf("activos = %+v", activos)
	}
	if len(todos) != 3 || todos[1].Activo {
		t.Errorf("todos = %+v", todos)
	}
	c.error("GET", "/socios?estado=raro", nil, http.StatusBadRequest)
}

func TestSocios_ListaVaciaEsArregloNoNull(t *testing.T) {
	c := nuevoCliente(t)
	for _, ruta := range []string{"/socios", "/clases", "/planes"} {
		cuerpo := strings.TrimSpace(c.llamar("GET", ruta, nil).Body.String())
		if cuerpo != "[]" {
			t.Errorf("GET %s sin datos = %s, se esperaba []", ruta, cuerpo)
		}
	}
}

func TestSocios_Actualizar(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)

	var socio gimnasio.SocioDTO
	c.exigir(http.StatusOK, "PUT", "/socios/1", map[string]string{"correo": "nuevo@correo.com"}, &socio)
	if socio.Correo != "nuevo@correo.com" || socio.Nombre != "Socio Numero 1" {
		t.Errorf("solo debía cambiar el correo: %+v", socio)
	}
	c.exigir(http.StatusOK, "PUT", "/socios/1", map[string]string{"nombre": "Nombre Nuevo", "correo": "otro@correo.com"}, &socio)
	if socio.Nombre != "Nombre Nuevo" || socio.Correo != "otro@correo.com" {
		t.Errorf("debían cambiar ambos: %+v", socio)
	}

	c.error("PUT", "/socios/1", map[string]string{}, http.StatusBadRequest)
	c.error("PUT", "/socios/99", map[string]string{"correo": "a@correo.com"}, http.StatusNotFound)
}

// TestSocios_ActualizarEsAtomico comprueba que un PUT con un nombre válido y un
// correo inválido NO cambia el nombre: la actualización se aplica completa o
// no se aplica.
func TestSocios_ActualizarEsAtomico(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)

	err := c.error("PUT", "/socios/1", map[string]string{"nombre": "Nombre Distinto", "correo": "malo"}, http.StatusBadRequest)
	if err.Campo != "correo" {
		t.Errorf("campo = %q", err.Campo)
	}
	var socio gimnasio.SocioDTO
	c.exigir(http.StatusOK, "GET", "/socios/1", nil, &socio)
	if socio.Nombre != "Socio Numero 1" {
		t.Errorf("el nombre cambió a pesar del error: %q", socio.Nombre)
	}
}

func TestSocios_BajaYReactivacion(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)

	var socio gimnasio.SocioDTO
	c.exigir(http.StatusOK, "DELETE", "/socios/1", nil, &socio)
	if socio.Activo {
		t.Error("el socio debía quedar inactivo")
	}
	c.error("DELETE", "/socios/1", nil, http.StatusConflict) // ya estaba de baja
	c.error("DELETE", "/socios/99", nil, http.StatusNotFound)

	c.exigir(http.StatusOK, "POST", "/socios/1/reactivar", nil, &socio)
	if !socio.Activo {
		t.Error("el socio debía quedar activo")
	}
	c.error("POST", "/socios/1/reactivar", nil, http.StatusConflict) // ya estaba activo
	c.error("POST", "/socios/99/reactivar", nil, http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// Planes y cotización
// ---------------------------------------------------------------------------

func TestPlanes_CrearYListar(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("Trimestral", 80, 90)
	c.crearPlan("mensual", 30, 30)

	var planes []gimnasio.PlanDTO
	c.exigir(http.StatusOK, "GET", "/planes", nil, &planes)
	if len(planes) != 2 || planes[0].Nombre != "mensual" || planes[1].Nombre != "trimestral" {
		t.Errorf("deben listarse por precio y con nombre en minúsculas: %+v", planes)
	}

	c.error("POST", "/planes", map[string]any{"nombre": "MENSUAL", "precio": 10, "duracion_dias": 30}, http.StatusConflict)
	c.error("POST", "/planes", map[string]any{"nombre": "x", "precio": 0, "duracion_dias": 30}, http.StatusBadRequest)
	c.error("POST", "/planes", map[string]any{"nombre": "x", "precio": 10, "duracion_dias": 0}, http.StatusBadRequest)
	c.error("POST", "/planes", map[string]any{"nombre": " ", "precio": 10, "duracion_dias": 30}, http.StatusBadRequest)
	c.error("POST", "/planes", `{"nombre":"x","precio":"gratis","duracion_dias":30}`, http.StatusBadRequest)
}

func TestPlanes_Cotizacion(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)

	casos := []struct {
		nombre string
		ruta   string
		total  float64
		sin    float64
	}{
		{"sin descuento por defecto", "/planes/mensual/cotizacion", 30, 30},
		{"ninguno explícito", "/planes/mensual/cotizacion?periodos=6&descuento=ninguno", 180, 180},
		{"permanencia 3 meses (5 %)", "/planes/mensual/cotizacion?periodos=3&descuento=permanencia", 85.5, 90},
		{"permanencia 6 meses (10 %)", "/planes/mensual/cotizacion?periodos=6&descuento=permanencia", 162, 180},
		{"permanencia 12 meses (15 %)", "/planes/mensual/cotizacion?periodos=12&descuento=permanencia", 306, 360},
		{"promocional 20 %", "/planes/mensual/cotizacion?periodos=6&descuento=promocional&porcentaje=20", 144, 180},
		{"nombre en mayúsculas", "/planes/MENSUAL/cotizacion?periodos=2", 60, 60},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			c.t = t
			var cotizacion gimnasio.CotizacionDTO
			c.exigir(http.StatusOK, "GET", caso.ruta, nil, &cotizacion)
			if cotizacion.Total != caso.total || cotizacion.TotalSinDescuento != caso.sin {
				t.Errorf("total=%v sin=%v, se esperaba %v y %v", cotizacion.Total, cotizacion.TotalSinDescuento, caso.total, caso.sin)
			}
			if cotizacion.Descuento == "" {
				t.Error("debe indicar qué política de descuento se aplicó")
			}
		})
	}

	c.t = t
	c.error("GET", "/planes/anual/cotizacion", nil, http.StatusNotFound)
	c.error("GET", "/planes/mensual/cotizacion?descuento=raro", nil, http.StatusBadRequest)
	c.error("GET", "/planes/mensual/cotizacion?periodos=abc", nil, http.StatusBadRequest)
	c.error("GET", "/planes/mensual/cotizacion?periodos=0", nil, http.StatusBadRequest)
	c.error("GET", "/planes/mensual/cotizacion?descuento=promocional&porcentaje=150", nil, http.StatusBadRequest)
	c.error("GET", "/planes/mensual/cotizacion?descuento=promocional&porcentaje=mucho", nil, http.StatusBadRequest)
}

// ---------------------------------------------------------------------------
// Membresías
// ---------------------------------------------------------------------------

func TestMembresias_AsignarConsultarYRenovar(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	socio := c.crearSocio(1)

	c.error("GET", "/socios/1/membresia", nil, http.StatusNotFound) // aún no tiene

	var membresia gimnasio.MembresiaDTO
	c.exigir(http.StatusCreated, "POST", "/socios/1/membresia", map[string]string{"plan": "Mensual"}, &membresia)
	if membresia.SocioID != socio.ID || membresia.Plan != "mensual" || !membresia.Vigente {
		t.Errorf("membresía inesperada: %+v", membresia)
	}
	if !membresia.Inicio.Equal(ahoraFijo) || !membresia.Fin.Equal(ahoraFijo.AddDate(0, 0, 30)) || membresia.DiasRestantes != 30 {
		t.Errorf("fechas inesperadas: %+v", membresia)
	}

	c.exigir(http.StatusOK, "GET", "/socios/1/membresia", nil, &membresia)
	if membresia.Plan != "mensual" {
		t.Errorf("GET devolvió %+v", membresia)
	}

	c.exigir(http.StatusOK, "POST", "/socios/1/membresia/renovar", nil, &membresia)
	if !membresia.Fin.Equal(ahoraFijo.AddDate(0, 0, 60)) {
		t.Errorf("renovar vigente debe sumar al final actual: fin=%v", membresia.Fin)
	}
}

func TestMembresias_RenovarUnaVencidaCuentaDesdeHoy(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	c.crearSocio(1)

	var membresia gimnasio.MembresiaDTO
	c.exigir(http.StatusCreated, "POST", "/socios/1/membresia", map[string]string{"plan": "mensual", "inicio": "2026-01-01"}, &membresia)
	if membresia.Vigente || membresia.DiasRestantes != 0 {
		t.Fatalf("una membresía de enero debe estar vencida: %+v", membresia)
	}
	c.exigir(http.StatusOK, "POST", "/socios/1/membresia/renovar", nil, &membresia)
	if !membresia.Vigente || !membresia.Fin.Equal(ahoraFijo.AddDate(0, 0, 30)) {
		t.Errorf("renovar una vencida debe contar desde hoy: %+v", membresia)
	}
}

func TestMembresias_Errores(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	c.crearSocio(1)
	c.crearSocio(2)
	c.exigir(http.StatusOK, "DELETE", "/socios/2", nil, nil)

	c.error("POST", "/socios/99/membresia", map[string]string{"plan": "mensual"}, http.StatusNotFound)
	c.error("POST", "/socios/1/membresia", map[string]string{"plan": "anual"}, http.StatusNotFound)
	c.error("POST", "/socios/2/membresia", map[string]string{"plan": "mensual"}, http.StatusConflict) // socio de baja
	c.error("POST", "/socios/1/membresia", map[string]string{"plan": "mensual", "inicio": "ayer"}, http.StatusBadRequest)
	c.error("POST", "/socios/1/membresia", map[string]string{}, http.StatusNotFound) // plan vacío = plan inexistente
	c.error("POST", "/socios/1/membresia/renovar", nil, http.StatusNotFound)         // no tiene membresía
	c.error("POST", "/socios/99/membresia/renovar", nil, http.StatusNotFound)
	c.error("GET", "/socios/99/membresia", nil, http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// Clases y reservas
// ---------------------------------------------------------------------------

func TestClases_CrearListarYConsultar(t *testing.T) {
	c := nuevoCliente(t)
	tarde := c.crearClase("Yoga", 10, "2026-12-09T18:00:00Z")
	temprano := c.crearClase("Spinning", 2, "2026-12-09T07:00:00Z")
	if tarde.ID != 1 || temprano.ID != 2 || tarde.CuposDisponibles != 10 || len(tarde.Inscritos) != 0 {
		t.Errorf("clases creadas inesperadas: %+v %+v", tarde, temprano)
	}

	var lista []gimnasio.ClaseDTO
	c.exigir(http.StatusOK, "GET", "/clases", nil, &lista)
	if len(lista) != 2 || lista[0].Nombre != "Spinning" {
		t.Errorf("deben listarse por horario: %+v", lista)
	}
	var clase gimnasio.ClaseDTO
	c.exigir(http.StatusOK, "GET", "/clases/1", nil, &clase)
	if clase.Nombre != "Yoga" {
		t.Errorf("clase = %+v", clase)
	}
	c.error("GET", "/clases/99", nil, http.StatusNotFound)
}

func TestClases_ErroresAlCrear(t *testing.T) {
	c := nuevoCliente(t)
	c.error("POST", "/clases", map[string]any{"nombre": "Yoga", "cupo": 10}, http.StatusBadRequest) // sin horario
	c.error("POST", "/clases", map[string]any{"nombre": "Yoga", "cupo": 0, "horario": "2026-12-09T18:00"}, http.StatusBadRequest)
	c.error("POST", "/clases", map[string]any{"nombre": "", "cupo": 5, "horario": "2026-12-09T18:00"}, http.StatusBadRequest)
	c.error("POST", "/clases", map[string]any{"nombre": "Yoga", "cupo": 5, "horario": "mañana"}, http.StatusBadRequest)
	c.error("POST", "/clases", `{"nombre":"Yoga","cupo":"cinco","horario":"2026-12-09T18:00"}`, http.StatusBadRequest)
}

func TestClases_Reservas(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	ana := c.socioConMembresia(1)
	luis := c.socioConMembresia(2)
	marta := c.socioConMembresia(3)
	sinPlan := c.crearSocio(4)
	clase := c.crearClase("Spinning", 2, "2026-12-09T18:00:00Z")
	ruta := fmt.Sprintf("/clases/%d/reservas", clase.ID)

	var resultado gimnasio.ClaseDTO
	c.exigir(http.StatusCreated, "POST", ruta, map[string]int{"socio_id": ana.ID}, &resultado)
	if len(resultado.Inscritos) != 1 || resultado.CuposDisponibles != 1 {
		t.Errorf("después de reservar: %+v", resultado)
	}

	c.error("POST", ruta, map[string]int{"socio_id": ana.ID}, http.StatusConflict)      // ya inscrita
	c.error("POST", ruta, map[string]int{"socio_id": sinPlan.ID}, http.StatusForbidden) // sin membresía
	c.error("POST", ruta, map[string]int{"socio_id": 99}, http.StatusNotFound)          // socio inexistente
	c.error("POST", ruta, map[string]int{}, http.StatusBadRequest)                      // falta socio_id
	c.error("POST", "/clases/99/reservas", map[string]int{"socio_id": ana.ID}, http.StatusNotFound)

	c.exigir(http.StatusCreated, "POST", ruta, map[string]int{"socio_id": luis.ID}, &resultado)
	c.error("POST", ruta, map[string]int{"socio_id": marta.ID}, http.StatusConflict) // sin cupos

	// Cancelar libera el cupo, y entonces Marta sí puede reservar.
	c.exigir(http.StatusOK, "DELETE", fmt.Sprintf("%s/%d", ruta, ana.ID), nil, &resultado)
	if resultado.CuposDisponibles != 1 {
		t.Errorf("cupos tras cancelar: %d", resultado.CuposDisponibles)
	}
	c.exigir(http.StatusCreated, "POST", ruta, map[string]int{"socio_id": marta.ID}, nil)

	c.error("DELETE", fmt.Sprintf("%s/%d", ruta, ana.ID), nil, http.StatusNotFound) // ya no tenía reserva
	c.error("DELETE", "/clases/99/reservas/1", nil, http.StatusNotFound)
	c.error("DELETE", ruta+"/abc", nil, http.StatusBadRequest)
}

// TestClases_LaMembresiaSeValidaElDiaDeLaClase: una membresía vigente hoy pero
// vencida el día de la clase no permite reservar.
func TestClases_LaMembresiaSeValidaElDiaDeLaClase(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	socio := c.socioConMembresia(1) // vigente hasta el 7 de enero de 2027

	cercana := c.crearClase("Esta semana", 5, "2026-12-15T18:00:00Z")
	lejana := c.crearClase("En febrero", 5, "2027-02-15T18:00:00Z")

	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/clases/%d/reservas", cercana.ID), map[string]int{"socio_id": socio.ID}, nil)
	c.error("POST", fmt.Sprintf("/clases/%d/reservas", lejana.ID), map[string]int{"socio_id": socio.ID}, http.StatusForbidden)
}

// ---------------------------------------------------------------------------
// Asistencia
// ---------------------------------------------------------------------------

func TestAsistencia_EntradaYSalida(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	c.socioConMembresia(1)

	var visita gimnasio.VisitaDTO
	c.exigir(http.StatusCreated, "POST", "/socios/1/entrada", map[string]string{"momento": "2026-12-08T10:30:00Z"}, &visita)
	if !visita.Abierta || visita.Salida != nil {
		t.Errorf("visita abierta inesperada: %+v", visita)
	}

	var presentes gimnasio.PresentesDTO
	c.exigir(http.StatusOK, "GET", "/asistencia/presentes", nil, &presentes)
	if presentes.Presentes != 1 {
		t.Errorf("presentes = %d", presentes.Presentes)
	}

	c.error("POST", "/socios/1/entrada", nil, http.StatusConflict) // ya está dentro

	c.exigir(http.StatusOK, "POST", "/socios/1/salida", map[string]string{"momento": "2026-12-08T12:00:00Z"}, &visita)
	if visita.Abierta || visita.Salida == nil || visita.DuracionSegundos != 5400 {
		t.Errorf("visita cerrada inesperada: %+v", visita)
	}
	c.exigir(http.StatusOK, "GET", "/asistencia/presentes", nil, &presentes)
	if presentes.Presentes != 0 {
		t.Errorf("presentes = %d", presentes.Presentes)
	}
	c.error("POST", "/socios/1/salida", nil, http.StatusConflict) // ya salió
}

func TestAsistencia_MomentoOpcionalUsaElReloj(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	c.socioConMembresia(1)

	var visita gimnasio.VisitaDTO
	c.exigir(http.StatusCreated, "POST", "/socios/1/entrada", nil, &visita) // sin cuerpo
	if !visita.Entrada.Equal(ahoraFijo) {
		t.Errorf("sin momento debe usar la hora actual: %v", visita.Entrada)
	}
}

func TestAsistencia_Errores(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	c.socioConMembresia(1)
	c.crearSocio(2) // sin membresía

	c.error("POST", "/socios/2/entrada", nil, http.StatusForbidden)
	c.error("POST", "/socios/99/entrada", nil, http.StatusNotFound)
	c.error("POST", "/socios/99/salida", nil, http.StatusNotFound)
	c.error("POST", "/socios/1/salida", nil, http.StatusConflict) // nunca entró
	c.error("POST", "/socios/1/entrada", map[string]string{"momento": "hoy mismo"}, http.StatusBadRequest)
	c.error("POST", "/socios/1/entrada", `{"hora":"10:00"}`, http.StatusBadRequest) // campo desconocido

	c.exigir(http.StatusCreated, "POST", "/socios/1/entrada", map[string]string{"momento": "2026-12-08T11:00:00Z"}, nil)
	c.error("POST", "/socios/1/salida", map[string]string{"momento": "2026-12-08T10:30:00Z"}, http.StatusBadRequest) // antes de entrar
	var presentes gimnasio.PresentesDTO
	c.exigir(http.StatusOK, "GET", "/asistencia/presentes", nil, &presentes)
	if presentes.Presentes != 1 {
		t.Error("tras una salida inválida el socio debe seguir dentro")
	}
}

func TestAsistencia_HistorialYFiltros(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)
	c.socioConMembresia(1)

	for _, dia := range []string{"08", "09", "10"} {
		c.exigir(http.StatusCreated, "POST", "/socios/1/entrada", map[string]string{"momento": "2026-12-" + dia + "T11:00:00Z"}, nil)
		c.exigir(http.StatusOK, "POST", "/socios/1/salida", map[string]string{"momento": "2026-12-" + dia + "T12:00:00Z"}, nil)
	}

	casos := []struct {
		ruta  string
		total int
	}{
		{"/socios/1/asistencias", 3},
		{"/socios/1/asistencias?desde=2026-12-09", 2},
		{"/socios/1/asistencias?hasta=2026-12-09", 2}, // «hasta» con solo el día incluye TODO ese día
		{"/socios/1/asistencias?desde=2026-12-09&hasta=2026-12-09", 1},
		{"/socios/1/asistencias?desde=2027-01-01", 0},
	}
	for _, caso := range casos {
		var resumen gimnasio.AsistenciaDTO
		c.exigir(http.StatusOK, "GET", caso.ruta, nil, &resumen)
		if resumen.Total != caso.total || len(resumen.Visitas) != caso.total {
			t.Errorf("%s: total=%d visitas=%d, se esperaba %d", caso.ruta, resumen.Total, len(resumen.Visitas), caso.total)
		}
	}
	c.error("GET", "/socios/1/asistencias?desde=pronto", nil, http.StatusBadRequest)
	c.error("GET", "/socios/99/asistencias", nil, http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// Pagos
// ---------------------------------------------------------------------------

func TestPagos_MetodosDePagoUsanLaInterfaz(t *testing.T) {
	c := nuevoCliente(t)
	var metodos []gimnasio.MetodoPagoDTO
	c.exigir(http.StatusOK, "GET", "/metodos-pago", nil, &metodos)

	esperado := map[string]float64{"efectivo": 0, "tarjeta": 3.5, "transferencia": 0.5}
	if len(metodos) != len(esperado) {
		t.Fatalf("métodos = %+v", metodos)
	}
	for _, m := range metodos {
		if comision, existe := esperado[m.Nombre]; !existe || comision != m.ComisionSobre100 {
			t.Errorf("método inesperado: %+v", m)
		}
	}
}

func TestPagos_RegistrarYConsultar(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)

	respuesta := c.llamar("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "Tarjeta", "fecha": "2026-12-08"})
	if respuesta.Code != http.StatusCreated || respuesta.Header().Get("Location") != "/pagos/1" {
		t.Fatalf("código %d, Location %q: %s", respuesta.Code, respuesta.Header().Get("Location"), respuesta.Body.String())
	}

	var pago gimnasio.PagoDTO
	c.exigir(http.StatusOK, "GET", "/pagos/1", nil, &pago)
	if pago.Monto != 30 || pago.Comision != 1.05 || pago.Total != 31.05 || pago.Metodo != "tarjeta" || pago.SocioID != 1 {
		t.Errorf("pago inesperado: %+v", pago)
	}

	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "transferencia"}, &pago)
	if pago.Comision != 0.5 || pago.Total != 30.5 || !pago.Fecha.Equal(ahoraFijo) {
		t.Errorf("transferencia sobre 30 con fecha por defecto: %+v", pago)
	}
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "efectivo"}, &pago)
	if pago.Comision != 0 || pago.Total != 30 {
		t.Errorf("efectivo no cobra comisión: %+v", pago)
	}
}

func TestPagos_Errores(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)
	c.crearSocio(2)
	c.exigir(http.StatusOK, "DELETE", "/socios/2", nil, nil)

	c.error("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "bitcoin"}, http.StatusBadRequest)
	if e := c.error("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": ""}, http.StatusBadRequest); e.Campo != "metodo" {
		t.Errorf("campo = %q", e.Campo)
	}
	c.error("POST", "/pagos", map[string]any{"socio_id": 1, "monto": -5, "metodo": "efectivo"}, http.StatusBadRequest)
	c.error("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 0, "metodo": "efectivo"}, http.StatusBadRequest)
	c.error("POST", "/pagos", map[string]any{"monto": 30, "metodo": "efectivo"}, http.StatusBadRequest) // sin socio_id
	c.error("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "efectivo", "fecha": "ayer"}, http.StatusBadRequest)
	c.error("POST", "/pagos", map[string]any{"socio_id": 99, "monto": 30, "metodo": "efectivo"}, http.StatusNotFound)
	c.error("POST", "/pagos", map[string]any{"socio_id": 2, "monto": 30, "metodo": "efectivo"}, http.StatusConflict) // socio de baja

	c.error("GET", "/pagos/99", nil, http.StatusNotFound)
	c.error("GET", "/pagos/abc", nil, http.StatusBadRequest)
	c.error("GET", "/pagos/99/comprobante", nil, http.StatusNotFound)
	c.error("GET", "/socios/99/pagos", nil, http.StatusNotFound)

	// Ningún intento fallido debe haber dejado un pago registrado.
	var pagos []gimnasio.PagoDTO
	c.exigir(http.StatusOK, "GET", "/socios/1/pagos", nil, &pagos)
	if len(pagos) != 0 {
		t.Errorf("no debía haber pagos: %+v", pagos)
	}
}

func TestPagos_ComprobanteEHistorial(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)
	c.crearSocio(2)
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "tarjeta", "fecha": "2026-12-08"}, nil)
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": 2, "monto": 80, "metodo": "efectivo"}, nil)
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": 1, "monto": 30, "metodo": "efectivo"}, nil)

	var comprobante gimnasio.ComprobanteDTO
	c.exigir(http.StatusOK, "GET", "/pagos/1/comprobante", nil, &comprobante)
	for _, esperado := range []string{"0001", "Socio Numero 1", "08/12/2026", "tarjeta", "$30.00", "$1.05", "$31.05"} {
		if !strings.Contains(comprobante.Texto, esperado) {
			t.Errorf("el comprobante no contiene %q:\n%s", esperado, comprobante.Texto)
		}
	}

	var historial []gimnasio.PagoDTO
	c.exigir(http.StatusOK, "GET", "/socios/1/pagos", nil, &historial)
	if len(historial) != 2 || historial[0].ID != 1 || historial[1].ID != 3 {
		t.Errorf("historial del socio 1: %+v", historial)
	}
}

func TestPagos_Ingresos(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)
	for _, p := range []map[string]any{
		{"socio_id": 1, "monto": 100, "metodo": "efectivo", "fecha": "2026-12-01"},
		{"socio_id": 1, "monto": 50, "metodo": "tarjeta", "fecha": "2026-12-02"},       // total 51.75
		{"socio_id": 1, "monto": 20, "metodo": "efectivo", "fecha": "2027-01-15"},      // otro mes
		{"socio_id": 1, "monto": 10, "metodo": "transferencia", "fecha": "2026-12-31"}, // total 10.50
	} {
		c.exigir(http.StatusCreated, "POST", "/pagos", p, nil)
	}

	var ingresos gimnasio.IngresosDTO
	c.exigir(http.StatusOK, "GET", "/reportes/ingresos?desde=2026-12-01&hasta=2026-12-31", nil, &ingresos)
	if ingresos.Total != 162.25 || ingresos.PorMetodo["efectivo"] != 100 || ingresos.PorMetodo["tarjeta"] != 51.75 || ingresos.PorMetodo["transferencia"] != 10.5 {
		t.Errorf("ingresos de diciembre: %+v", ingresos)
	}
	c.exigir(http.StatusOK, "GET", "/reportes/ingresos", nil, &ingresos) // sin límites
	if ingresos.Total != 182.25 {
		t.Errorf("ingresos totales: %+v", ingresos)
	}
	c.exigir(http.StatusOK, "GET", "/reportes/ingresos?desde=2030-01-01", nil, &ingresos)
	if ingresos.Total != 0 || ingresos.PorMetodo == nil {
		t.Errorf("sin pagos en el rango: %+v", ingresos)
	}
	c.error("GET", "/reportes/ingresos?desde=nunca", nil, http.StatusBadRequest)
}

// ---------------------------------------------------------------------------
// Infraestructura HTTP
// ---------------------------------------------------------------------------

func TestMiddlewareRecuperaUnPanic(t *testing.T) {
	manejador := conRecuperacion(nil2Logger(), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("fallo inesperado de prueba")
	}))
	c := &cliente{t: t, manejador: manejador}
	err := c.error("GET", "/", nil, http.StatusInternalServerError)
	if strings.Contains(err.Error, "fallo inesperado") {
		t.Errorf("no debe revelar detalles internos al cliente: %q", err.Error)
	}
}

func TestFechasAceptadas(t *testing.T) {
	validas := []string{"2026-12-08", "2026-12-08T18:00", "2026-12-08 18:00", "2026-12-08T18:00:00", "2026-12-08T18:00:00-05:00", "2026-12-08T18:00:00Z"}
	for _, texto := range validas {
		if fecha, err := parsearFecha("f", texto, false); err != nil || fecha.IsZero() {
			t.Errorf("%q debía ser válida: %v", texto, err)
		}
	}
	if fecha, err := parsearFecha("f", "", false); err != nil || !fecha.IsZero() {
		t.Error("texto vacío debe dar la fecha cero sin error")
	}
	inicioDia, _ := parsearFecha("f", "2026-12-08", false)
	finDia, _ := parsearFecha("f", "2026-12-08", true)
	if finDia.Sub(inicioDia) != 24*time.Hour-time.Second {
		t.Errorf("finDeDia debe ser 23:59:59 del mismo día: %v", finDia)
	}
	if _, err := parsearFecha("f", "08/12/2026", false); err == nil {
		t.Error("el formato dd/mm/aaaa no debe aceptarse")
	}
}
