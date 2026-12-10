// Package api expone GymGo como una aplicación web: servicios HTTP que reciben
// y responden JSON, construidos solo con net/http y encoding/json.
//
// Esta capa NO contiene reglas de negocio ni toca el estado compartido: cada
// manejador hace tres cosas (leer la petición, llamar a gimnasio.Servicio y
// escribir la respuesta). La seguridad frente a solicitudes simultáneas está
// en el servicio, que es quien tiene el candado.
package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"gymgo/internal/gimnasio"
)

// servidor agrupa los manejadores. Solo guarda el servicio; no tiene estado
// propio que pueda corromperse entre solicitudes.
type servidor struct {
	servicio *gimnasio.Servicio
}

// ruta describe un servicio web: su patrón («MÉTODO /ruta»), para qué sirve y
// la función que lo atiende. La misma lista se usa para registrar las rutas
// y para generar el índice de GET /, así que la documentación nunca se
// desactualiza respecto de lo que el servidor realmente ofrece.
type ruta struct {
	patron      string
	descripcion string
	manejador   http.HandlerFunc
}

// NuevoServidor construye el manejador HTTP de toda la aplicación.
// Si logger es nil, no se registran las peticiones.
func NuevoServidor(servicio *gimnasio.Servicio, logger *log.Logger) http.Handler {
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	s := &servidor{servicio: servicio}
	rutas := s.rutas()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { indice(w, rutas) })
	for _, r := range rutas {
		mux.HandleFunc(r.patron, r.manejador)
	}
	// Cualquier otra ruta o método no previsto responde JSON, no texto plano.
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		responder(w, http.StatusNotFound, respuestaError{Error: "ruta no encontrada o método no permitido; consulte GET / para ver los servicios"})
	})

	return conRegistro(logger, conRecuperacion(logger, mux))
}

// rutas es la lista completa de servicios web.
func (s *servidor) rutas() []ruta {
	return []ruta{
		// Sistema
		{"GET /salud", "Comprueba que el servidor está activo", s.salud},

		// Socios
		{"POST /socios", "Registra un socio", s.crearSocio},
		{"GET /socios", "Lista los socios (?estado=todos incluye los dados de baja)", s.listarSocios},
		{"GET /socios/{id}", "Consulta un socio", s.obtenerSocio},
		{"PUT /socios/{id}", "Actualiza el nombre y/o el correo de un socio", s.actualizarSocio},
		{"DELETE /socios/{id}", "Da de baja a un socio (no borra su historial)", s.darDeBajaSocio},
		{"POST /socios/{id}/reactivar", "Reactiva a un socio dado de baja", s.reactivarSocio},

		// Planes y membresías
		{"POST /planes", "Crea un plan de membresía", s.crearPlan},
		{"GET /planes", "Lista los planes por precio", s.listarPlanes},
		{"GET /planes/{nombre}/cotizacion", "Cotiza un plan (?periodos=6&descuento=permanencia|promocional&porcentaje=20)", s.cotizar},
		{"POST /socios/{id}/membresia", "Asigna un plan a un socio", s.asignarMembresia},
		{"GET /socios/{id}/membresia", "Consulta la membresía de un socio", s.obtenerMembresia},
		{"POST /socios/{id}/membresia/renovar", "Renueva la membresía de un socio", s.renovarMembresia},

		// Clases
		{"POST /clases", "Programa una clase", s.crearClase},
		{"GET /clases", "Lista las clases por horario", s.listarClases},
		{"GET /clases/{id}", "Consulta una clase y sus inscritos", s.obtenerClase},
		{"POST /clases/{id}/reservas", "Reserva un cupo para un socio", s.reservarCupo},
		{"DELETE /clases/{id}/reservas/{socio_id}", "Cancela la reserva de un socio", s.cancelarReserva},

		// Asistencia
		{"POST /socios/{id}/entrada", "Registra la entrada de un socio al gimnasio", s.registrarEntrada},
		{"POST /socios/{id}/salida", "Registra la salida de un socio", s.registrarSalida},
		{"GET /socios/{id}/asistencias", "Visitas de un socio (?desde=&hasta=)", s.asistencias},
		{"GET /asistencia/presentes", "Cuántos socios hay dentro ahora", s.presentes},

		// Pagos
		{"GET /metodos-pago", "Métodos de pago aceptados y su comisión", s.metodosPago},
		{"POST /pagos", "Registra un pago", s.crearPago},
		{"GET /pagos/{id}", "Consulta un pago", s.obtenerPago},
		{"GET /pagos/{id}/comprobante", "Comprobante de un pago", s.comprobante},
		{"GET /socios/{id}/pagos", "Historial de pagos de un socio", s.pagosDeSocio},
		{"GET /reportes/ingresos", "Ingresos de un periodo (?desde=&hasta=)", s.ingresos},
	}
}

// indice responde GET /: lista todos los servicios disponibles.
func indice(w http.ResponseWriter, rutas []ruta) {
	type servicioWeb struct {
		Ruta        string `json:"ruta"`
		Descripcion string `json:"descripcion"`
	}
	lista := make([]servicioWeb, 0, len(rutas)+1)
	lista = append(lista, servicioWeb{"GET /", "Lista los servicios disponibles"})
	for _, r := range rutas {
		lista = append(lista, servicioWeb{r.patron, r.descripcion})
	}
	responder(w, http.StatusOK, map[string]any{
		"sistema":   "GymGo",
		"servicios": lista,
	})
}

// ---------------------------------------------------------------------------
// Sistema
// ---------------------------------------------------------------------------

func (s *servidor) salud(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, map[string]string{"estado": "activo"})
}

// ---------------------------------------------------------------------------
// Socios
// ---------------------------------------------------------------------------

func (s *servidor) crearSocio(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Nombre string `json:"nombre"`
		Cedula string `json:"cedula"`
		Correo string `json:"correo"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	socio, err := s.servicio.RegistrarSocio(entrada.Nombre, entrada.Cedula, entrada.Correo)
	if err != nil {
		fallar(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/socios/%d", socio.ID))
	responder(w, http.StatusCreated, socio)
}

func (s *servidor) listarSocios(w http.ResponseWriter, r *http.Request) {
	incluirBajas := false
	switch estado := r.URL.Query().Get("estado"); estado {
	case "", "activos":
	case "todos":
		incluirBajas = true
	default:
		fallar(w, peticionInvalida("el parámetro \"estado\" debe ser activos o todos (llegó %q)", estado))
		return
	}
	responder(w, http.StatusOK, s.servicio.ListarSocios(incluirBajas))
}

func (s *servidor) obtenerSocio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	socio, err := s.servicio.ObtenerSocio(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, socio)
}

func (s *servidor) actualizarSocio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	// Los campos son punteros para distinguir «no enviado» (nil) de «enviado vacío».
	var entrada struct {
		Nombre *string `json:"nombre"`
		Correo *string `json:"correo"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	socio, err := s.servicio.ActualizarSocio(id, entrada.Nombre, entrada.Correo)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, socio)
}

func (s *servidor) darDeBajaSocio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	socio, err := s.servicio.DarDeBajaSocio(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, socio)
}

func (s *servidor) reactivarSocio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	socio, err := s.servicio.ReactivarSocio(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, socio)
}

// ---------------------------------------------------------------------------
// Planes y membresías
// ---------------------------------------------------------------------------

func (s *servidor) crearPlan(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Nombre       string  `json:"nombre"`
		Precio       float64 `json:"precio"`
		DuracionDias int     `json:"duracion_dias"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	plan, err := s.servicio.CrearPlan(entrada.Nombre, entrada.Precio, entrada.DuracionDias)
	if err != nil {
		fallar(w, err)
		return
	}
	w.Header().Set("Location", "/planes")
	responder(w, http.StatusCreated, plan)
}

func (s *servidor) listarPlanes(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, s.servicio.ListarPlanes())
}

func (s *servidor) cotizar(w http.ResponseWriter, r *http.Request) {
	periodos, err := enteroDeConsulta(r, "periodos", 1)
	if err != nil {
		fallar(w, err)
		return
	}
	porcentaje, err := decimalDeConsulta(r, "porcentaje")
	if err != nil {
		fallar(w, err)
		return
	}
	cotizacion, err := s.servicio.Cotizar(r.PathValue("nombre"), periodos, r.URL.Query().Get("descuento"), porcentaje)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, cotizacion)
}

func (s *servidor) asignarMembresia(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	var entrada struct {
		Plan   string `json:"plan"`
		Inicio string `json:"inicio"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	inicio, err := parsearFecha("inicio", entrada.Inicio, false)
	if err != nil {
		fallar(w, err)
		return
	}
	membresia, err := s.servicio.AsignarMembresia(id, entrada.Plan, inicio)
	if err != nil {
		fallar(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/socios/%d/membresia", id))
	responder(w, http.StatusCreated, membresia)
}

func (s *servidor) obtenerMembresia(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	membresia, err := s.servicio.ObtenerMembresia(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, membresia)
}

func (s *servidor) renovarMembresia(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	membresia, err := s.servicio.RenovarMembresia(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, membresia)
}

// ---------------------------------------------------------------------------
// Clases
// ---------------------------------------------------------------------------

func (s *servidor) crearClase(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Nombre  string `json:"nombre"`
		Cupo    int    `json:"cupo"`
		Horario string `json:"horario"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	horario, err := parsearFecha("horario", entrada.Horario, false)
	if err != nil {
		fallar(w, err)
		return
	}
	if horario.IsZero() {
		fallar(w, peticionInvalida("el campo \"horario\" es obligatorio"))
		return
	}
	clase, err := s.servicio.CrearClase(entrada.Nombre, entrada.Cupo, horario)
	if err != nil {
		fallar(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/clases/%d", clase.ID))
	responder(w, http.StatusCreated, clase)
}

func (s *servidor) listarClases(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, s.servicio.ListarClases())
}

func (s *servidor) obtenerClase(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	clase, err := s.servicio.ObtenerClase(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, clase)
}

func (s *servidor) reservarCupo(w http.ResponseWriter, r *http.Request) {
	idClase, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	var entrada struct {
		SocioID int `json:"socio_id"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	if entrada.SocioID <= 0 {
		fallar(w, peticionInvalida("el campo \"socio_id\" es obligatorio y debe ser un número positivo"))
		return
	}
	clase, err := s.servicio.ReservarCupo(idClase, entrada.SocioID)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusCreated, clase)
}

func (s *servidor) cancelarReserva(w http.ResponseWriter, r *http.Request) {
	idClase, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	idSocio, err := idDeRuta(r, "socio_id")
	if err != nil {
		fallar(w, err)
		return
	}
	clase, err := s.servicio.CancelarReserva(idClase, idSocio)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, clase)
}

// ---------------------------------------------------------------------------
// Asistencia
// ---------------------------------------------------------------------------

// momentoOpcional lee el cuerpo opcional {"momento": "..."} de entrada y salida.
func momentoOpcional(w http.ResponseWriter, r *http.Request) (time.Time, error) {
	var entrada struct {
		Momento string `json:"momento"`
	}
	if err := leerJSONOpcional(w, r, &entrada); err != nil {
		return time.Time{}, err
	}
	return parsearFecha("momento", entrada.Momento, false)
}

func (s *servidor) registrarEntrada(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	momento, err := momentoOpcional(w, r)
	if err != nil {
		fallar(w, err)
		return
	}
	visita, err := s.servicio.RegistrarEntrada(id, momento)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusCreated, visita)
}

func (s *servidor) registrarSalida(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	momento, err := momentoOpcional(w, r)
	if err != nil {
		fallar(w, err)
		return
	}
	visita, err := s.servicio.RegistrarSalida(id, momento)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, visita)
}

func (s *servidor) asistencias(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	desde, err := fechaDeConsulta(r, "desde", false)
	if err != nil {
		fallar(w, err)
		return
	}
	hasta, err := fechaDeConsulta(r, "hasta", true)
	if err != nil {
		fallar(w, err)
		return
	}
	resumen, err := s.servicio.Asistencias(id, desde, hasta)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, resumen)
}

func (s *servidor) presentes(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, s.servicio.Presentes())
}

// ---------------------------------------------------------------------------
// Pagos
// ---------------------------------------------------------------------------

func (s *servidor) metodosPago(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, s.servicio.MetodosPago())
}

func (s *servidor) crearPago(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		SocioID int     `json:"socio_id"`
		Monto   float64 `json:"monto"`
		Metodo  string  `json:"metodo"`
		Fecha   string  `json:"fecha"`
	}
	if err := leerJSON(w, r, &entrada); err != nil {
		fallar(w, err)
		return
	}
	if entrada.SocioID <= 0 {
		fallar(w, peticionInvalida("el campo \"socio_id\" es obligatorio y debe ser un número positivo"))
		return
	}
	fecha, err := parsearFecha("fecha", entrada.Fecha, false)
	if err != nil {
		fallar(w, err)
		return
	}
	pago, err := s.servicio.RegistrarPago(entrada.SocioID, entrada.Monto, entrada.Metodo, fecha)
	if err != nil {
		fallar(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/pagos/%d", pago.ID))
	responder(w, http.StatusCreated, pago)
}

func (s *servidor) obtenerPago(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	pago, err := s.servicio.ObtenerPago(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, pago)
}

func (s *servidor) comprobante(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	comprobante, err := s.servicio.Comprobante(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, comprobante)
}

func (s *servidor) pagosDeSocio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		fallar(w, err)
		return
	}
	pagos, err := s.servicio.PagosDeSocio(id)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, pagos)
}

func (s *servidor) ingresos(w http.ResponseWriter, r *http.Request) {
	desde, err := fechaDeConsulta(r, "desde", false)
	if err != nil {
		fallar(w, err)
		return
	}
	hasta, err := fechaDeConsulta(r, "hasta", true)
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, s.servicio.Ingresos(desde, hasta))
}
