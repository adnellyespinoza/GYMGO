package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"gymgo/internal/asistencia"
	"gymgo/internal/clases"
	"gymgo/internal/membresias"
	"gymgo/internal/pagos"
	"gymgo/internal/socios"
	"gymgo/internal/validacion"
)

// ---------------------------------------------------------------------------
// Errores de la capa HTTP
// ---------------------------------------------------------------------------

// errorPeticion es un error del cliente en la forma de la petición (JSON mal
// formado, id que no es un número, parámetro ausente…). Siempre es un 400.
type errorPeticion struct{ mensaje string }

func (e *errorPeticion) Error() string { return e.mensaje }

func peticionInvalida(formato string, args ...any) error {
	return &errorPeticion{mensaje: fmt.Sprintf(formato, args...)}
}

// respuestaError es el cuerpo JSON de toda respuesta de error. «campo» solo
// aparece cuando el fallo es de validación de un dato concreto.
type respuestaError struct {
	Error string `json:"error"`
	Campo string `json:"campo,omitempty"`
}

// estadoDe traduce un error del dominio al código HTTP que le corresponde.
//
// Todos los errores del dominio se envuelven con fmt.Errorf("...: %w", err),
// por eso aquí se usa errors.Is / errors.As y no una comparación directa: así
// el error original se reconoce aunque venga con contexto añadido.
func estadoDe(err error) int {
	var (
		errCampo   *validacion.ErrorCampo
		errPeticio *errorPeticion
	)
	switch {
	case errors.As(err, &errPeticio), errors.As(err, &errCampo):
		return http.StatusBadRequest // 400: el cliente envió algo inválido

	case errors.Is(err, socios.ErrNoEncontrado),
		errors.Is(err, membresias.ErrPlanNoEncontrado),
		errors.Is(err, membresias.ErrSinMembresia),
		errors.Is(err, clases.ErrClaseNoEncontrada),
		errors.Is(err, clases.ErrSinReserva),
		errors.Is(err, pagos.ErrPagoNoEncontrado):
		return http.StatusNotFound // 404: el recurso no existe

	case errors.Is(err, asistencia.ErrAccesoDenegado),
		errors.Is(err, clases.ErrSinMembresiaVigente):
		return http.StatusForbidden // 403: existe, pero la regla de negocio lo impide

	case errors.Is(err, socios.ErrCedulaDuplicada),
		errors.Is(err, socios.ErrSocioInactivo),
		errors.Is(err, socios.ErrYaActivo),
		errors.Is(err, membresias.ErrPlanDuplicado),
		errors.Is(err, membresias.ErrSocioNoDisponible),
		errors.Is(err, clases.ErrCupoAgotado),
		errors.Is(err, clases.ErrYaInscrito),
		errors.Is(err, clases.ErrCupoInsuficiente),
		errors.Is(err, asistencia.ErrEntradaAbierta),
		errors.Is(err, asistencia.ErrSinEntrada):
		return http.StatusConflict // 409: choca con el estado actual del sistema

	case errors.Is(err, membresias.ErrDescuentoInvalido),
		errors.Is(err, asistencia.ErrSalidaAnterior),
		errors.Is(err, pagos.ErrMetodoInvalido):
		return http.StatusBadRequest

	default:
		return http.StatusInternalServerError // 500: algo que no se previó
	}
}

// ---------------------------------------------------------------------------
// Respuestas
// ---------------------------------------------------------------------------

// responder escribe un valor como JSON con el código indicado.
//
// El valor se serializa ANTES de escribir nada. Si la serialización falla (por
// ejemplo, un número infinito, que JSON no puede representar), todavía se está
// a tiempo de responder un 500 claro; si se escribiera primero el código 200,
// el cliente recibiría «éxito» con el cuerpo vacío.
func responder(w http.ResponseWriter, estado int, valor any) {
	datos, err := json.Marshal(valor)
	if err != nil {
		estado = http.StatusInternalServerError
		datos = []byte(`{"error":"error interno del servidor"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	// Si el cliente se desconectó, no hay a quién avisarle: el error se ignora.
	_, _ = w.Write(append(datos, '\n'))
}

// fallar convierte un error en una respuesta JSON con el código adecuado.
// Los errores inesperados (500) no revelan detalles internos al cliente.
func fallar(w http.ResponseWriter, err error) {
	estado := estadoDe(err)
	cuerpo := respuestaError{Error: err.Error()}

	var errCampo *validacion.ErrorCampo
	if errors.As(err, &errCampo) {
		cuerpo.Campo = errCampo.Campo
	}
	if estado == http.StatusInternalServerError {
		cuerpo.Error = "error interno del servidor"
	}
	responder(w, estado, cuerpo)
}

// ---------------------------------------------------------------------------
// Lectura de la petición
// ---------------------------------------------------------------------------

// limiteCuerpo es el tamaño máximo aceptado para un cuerpo JSON (1 MiB).
const limiteCuerpo = 1 << 20

// leerJSON decodifica el cuerpo de la petición en destino con reglas estrictas:
// tamaño limitado, sin campos desconocidos (un «corrreo» mal escrito se avisa
// en lugar de ignorarse) y un solo objeto JSON.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, limiteCuerpo)
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(destino); err != nil {
		return traducirErrorJSON(err)
	}
	if decodificador.More() {
		return peticionInvalida("el cuerpo debe contener un único objeto JSON")
	}
	return nil
}

// leerJSONOpcional es como leerJSON, pero un cuerpo vacío es válido.
// Sirve para servicios cuyos datos son todos opcionales.
func leerJSONOpcional(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, limiteCuerpo)
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(destino); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return traducirErrorJSON(err)
	}
	return nil
}

// traducirErrorJSON convierte los errores técnicos de encoding/json en
// mensajes que un cliente de la API pueda entender.
func traducirErrorJSON(err error) error {
	var (
		sintaxis *json.SyntaxError
		tipo     *json.UnmarshalTypeError
		limite   *http.MaxBytesError
	)
	switch {
	case errors.Is(err, io.EOF):
		return peticionInvalida("el cuerpo está vacío: se esperaba un objeto JSON")
	case errors.As(err, &sintaxis):
		return peticionInvalida("JSON mal formado (error cerca de la posición %d)", sintaxis.Offset)
	case errors.As(err, &tipo):
		return peticionInvalida("el campo %q tiene un tipo incorrecto: se esperaba %s", tipo.Field, nombreDeTipo(tipo.Type.Kind().String()))
	case errors.As(err, &limite):
		return peticionInvalida("el cuerpo supera el límite de %d bytes", limite.Limit)
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		campo := strings.TrimPrefix(err.Error(), "json: unknown field ")
		return peticionInvalida("campo desconocido: %s", campo)
	default:
		return peticionInvalida("cuerpo inválido: %v", err)
	}
}

// nombreDeTipo da el nombre en español del tipo que se esperaba.
func nombreDeTipo(tipo string) string {
	switch {
	case strings.HasPrefix(tipo, "int"), strings.HasPrefix(tipo, "uint"):
		return "un número entero"
	case strings.HasPrefix(tipo, "float"):
		return "un número"
	case tipo == "string":
		return "un texto"
	case tipo == "bool":
		return "verdadero o falso"
	default:
		return tipo
	}
}

// idDeRuta lee un parámetro numérico de la ruta, como el {id} de /socios/{id}.
func idDeRuta(r *http.Request, nombre string) (int, error) {
	texto := r.PathValue(nombre)
	id, err := strconv.Atoi(texto)
	if err != nil || id <= 0 {
		return 0, peticionInvalida("%s debe ser un número entero positivo (llegó %q)", nombre, texto)
	}
	return id, nil
}

// enteroDeConsulta lee un parámetro numérico de la URL (?periodos=6).
// Si no viene, devuelve porDefecto.
func enteroDeConsulta(r *http.Request, nombre string, porDefecto int) (int, error) {
	texto := r.URL.Query().Get(nombre)
	if texto == "" {
		return porDefecto, nil
	}
	valor, err := strconv.Atoi(texto)
	if err != nil {
		return 0, peticionInvalida("el parámetro %q debe ser un número entero (llegó %q)", nombre, texto)
	}
	return valor, nil
}

// decimalDeConsulta lee un parámetro decimal de la URL (?porcentaje=12.5).
func decimalDeConsulta(r *http.Request, nombre string) (float64, error) {
	texto := r.URL.Query().Get(nombre)
	if texto == "" {
		return 0, nil
	}
	valor, err := strconv.ParseFloat(texto, 64)
	if err != nil {
		return 0, peticionInvalida("el parámetro %q debe ser un número (llegó %q)", nombre, texto)
	}
	return valor, nil
}

// fechaDeConsulta lee una fecha opcional de la URL (?desde=2026-12-01).
// Si falta devuelve la fecha cero, que el servicio interpreta como «sin límite».
func fechaDeConsulta(r *http.Request, nombre string, finDeDia bool) (time.Time, error) {
	return parsearFecha(nombre, r.URL.Query().Get(nombre), finDeDia)
}

// formatosDeFecha son las formas de escribir una fecha que acepta la API.
// Los formatos sin zona horaria se interpretan como UTC.
var formatosDeFecha = []string{
	time.RFC3339, // 2026-12-10T18:00:00-05:00
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04",
	"2006-01-02",
}

// parsearFecha convierte un texto en fecha. Un texto vacío da la fecha cero.
// Si finDeDia es true y el texto trae solo el día («2026-12-31»), se toma el
// ÚLTIMO instante de ese día: así «hasta=2026-12-31» incluye lo ocurrido el 31.
func parsearFecha(campo, texto string, finDeDia bool) (time.Time, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return time.Time{}, nil
	}
	for _, formato := range formatosDeFecha {
		fecha, err := time.Parse(formato, texto)
		if err != nil {
			continue
		}
		if finDeDia && formato == "2006-01-02" {
			fecha = fecha.Add(24*time.Hour - time.Second)
		}
		return fecha, nil
	}
	return time.Time{}, &validacion.ErrorCampo{
		Campo:  campo,
		Motivo: "formato de fecha no válido; use 2026-12-31 o 2026-12-31T18:00:00-05:00",
	}
}

// ---------------------------------------------------------------------------
// Middleware: código que envuelve a todas las rutas
// ---------------------------------------------------------------------------

// registroEstado recuerda qué código de estado escribió el manejador, para
// poder mostrarlo en el registro de peticiones.
type registroEstado struct {
	http.ResponseWriter
	estado int
}

func (r *registroEstado) WriteHeader(estado int) {
	r.estado = estado
	r.ResponseWriter.WriteHeader(estado)
}

// conRegistro escribe una línea por petición: método, ruta, código y duración.
func conRegistro(logger *log.Logger, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		envoltorio := &registroEstado{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(envoltorio, r)
		logger.Printf("%-6s %-40s %d (%s)", r.Method, r.URL.RequestURI(), envoltorio.estado, time.Since(inicio).Round(time.Microsecond))
	})
}

// conRecuperacion evita que un fallo inesperado (panic) dentro de un manejador
// tumbe el servidor completo: se registra con su traza y el cliente recibe un 500.
func conRecuperacion(logger *log.Logger, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if causa := recover(); causa != nil {
				logger.Printf("PANIC en %s %s: %v\n%s", r.Method, r.URL.Path, causa, debug.Stack())
				responder(w, http.StatusInternalServerError, respuestaError{Error: "error interno del servidor"})
			}
		}()
		siguiente.ServeHTTP(w, r)
	})
}
