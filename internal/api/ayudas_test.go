package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gymgo/internal/gimnasio"
)

// ahoraFijo es el «hoy» de todas las pruebas: así los resultados no dependen
// del día en que se ejecuten.
var ahoraFijo = time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)

// servicioDePrueba crea un gimnasio vacío con el reloj fijo.
func servicioDePrueba(t testing.TB) *gimnasio.Servicio {
	t.Helper()
	servicio, err := gimnasio.NewServicio(func() time.Time { return ahoraFijo })
	if err != nil {
		t.Fatalf("no se pudo crear el servicio: %v", err)
	}
	return servicio
}

// cedulaNumero genera una cédula ecuatoriana VÁLIDA y distinta para cada n
// (0 <= n < 1.000.000): prefijo de provincia 09, el número n con ceros a la
// izquierda y el dígito verificador calculado con el algoritmo módulo 10.
func cedulaNumero(n int) string {
	base := fmt.Sprintf("09%07d", n)
	suma := 0
	for i := 0; i < 9; i++ {
		valor := int(base[i] - '0')
		if i%2 == 0 {
			valor *= 2
			if valor > 9 {
				valor -= 9
			}
		}
		suma += valor
	}
	return fmt.Sprintf("%s%d", base, (10-suma%10)%10)
}

// ---------------------------------------------------------------------------
// Cliente en memoria: llama directamente al manejador, sin red.
// ---------------------------------------------------------------------------

type cliente struct {
	t         *testing.T
	manejador http.Handler
}

func nuevoCliente(t *testing.T) *cliente {
	t.Helper()
	return &cliente{t: t, manejador: NuevoServidor(servicioDePrueba(t), nil)}
}

// aReader convierte el cuerpo de una prueba en un io.Reader: un string se
// envía tal cual (útil para probar JSON inválido), nil no envía nada y
// cualquier otro valor se serializa como JSON.
func aReader(t testing.TB, cuerpo any) io.Reader {
	t.Helper()
	switch v := cuerpo.(type) {
	case nil:
		return nil
	case string:
		return strings.NewReader(v)
	default:
		datos, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("no se pudo serializar el cuerpo: %v", err)
		}
		return bytes.NewReader(datos)
	}
}

// llamar ejecuta una petición y devuelve la respuesta completa.
func (c *cliente) llamar(metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	c.t.Helper()
	peticion := httptest.NewRequest(metodo, ruta, aReader(c.t, cuerpo))
	respuesta := httptest.NewRecorder()
	c.manejador.ServeHTTP(respuesta, peticion)
	return respuesta
}

// pedir ejecuta una petición, decodifica el JSON de la respuesta en destino
// (si no es nil) y devuelve el código de estado.
func (c *cliente) pedir(metodo, ruta string, cuerpo any, destino any) int {
	c.t.Helper()
	respuesta := c.llamar(metodo, ruta, cuerpo)
	if destino != nil && respuesta.Body.Len() > 0 {
		if err := json.Unmarshal(respuesta.Body.Bytes(), destino); err != nil {
			c.t.Fatalf("%s %s: la respuesta no es el JSON esperado: %v\ncuerpo: %s", metodo, ruta, err, respuesta.Body.String())
		}
	}
	return respuesta.Code
}

// exigir hace la petición y falla la prueba si el código no es el esperado.
func (c *cliente) exigir(esperado int, metodo, ruta string, cuerpo any, destino any) {
	c.t.Helper()
	respuesta := c.llamar(metodo, ruta, cuerpo)
	if respuesta.Code != esperado {
		c.t.Fatalf("%s %s: código %d, se esperaba %d\ncuerpo: %s", metodo, ruta, respuesta.Code, esperado, respuesta.Body.String())
	}
	if destino != nil && respuesta.Body.Len() > 0 {
		if err := json.Unmarshal(respuesta.Body.Bytes(), destino); err != nil {
			c.t.Fatalf("%s %s: la respuesta no es el JSON esperado: %v\ncuerpo: %s", metodo, ruta, err, respuesta.Body.String())
		}
	}
}

// error devuelve el cuerpo de error de una respuesta fallida.
func (c *cliente) error(metodo, ruta string, cuerpo any, esperado int) respuestaError {
	c.t.Helper()
	var resultado respuestaError
	c.exigir(esperado, metodo, ruta, cuerpo, &resultado)
	if resultado.Error == "" {
		c.t.Fatalf("%s %s: el error no trae mensaje", metodo, ruta)
	}
	return resultado
}

// Fixtures: pasos que casi todas las pruebas necesitan.

func (c *cliente) crearPlan(nombre string, precio float64, dias int) {
	c.t.Helper()
	c.exigir(http.StatusCreated, "POST", "/planes", map[string]any{"nombre": nombre, "precio": precio, "duracion_dias": dias}, nil)
}

func (c *cliente) crearSocio(n int) gimnasio.SocioDTO {
	c.t.Helper()
	var socio gimnasio.SocioDTO
	c.exigir(http.StatusCreated, "POST", "/socios", map[string]string{
		"nombre": fmt.Sprintf("Socio Numero %d", n),
		"cedula": cedulaNumero(n),
		"correo": fmt.Sprintf("socio%d@correo.com", n),
	}, &socio)
	return socio
}

func (c *cliente) asignarMensual(idSocio int) {
	c.t.Helper()
	c.exigir(http.StatusCreated, "POST", fmt.Sprintf("/socios/%d/membresia", idSocio), map[string]string{"plan": "mensual"}, nil)
}

// socioConMembresia crea un socio con el plan mensual ya asignado desde hoy.
func (c *cliente) socioConMembresia(n int) gimnasio.SocioDTO {
	c.t.Helper()
	socio := c.crearSocio(n)
	c.asignarMensual(socio.ID)
	return socio
}

func (c *cliente) crearClase(nombre string, cupo int, horario string) gimnasio.ClaseDTO {
	c.t.Helper()
	var clase gimnasio.ClaseDTO
	c.exigir(http.StatusCreated, "POST", "/clases", map[string]any{"nombre": nombre, "cupo": cupo, "horario": horario}, &clase)
	return clase
}

// ---------------------------------------------------------------------------
// Cliente de red real: para las pruebas de concurrencia.
// ---------------------------------------------------------------------------

// clienteRed envía peticiones por HTTP real a un httptest.Server, de modo que
// cada una la atiende su propia goroutine del servidor, igual que en producción.
type clienteRed struct {
	base string
	http *http.Client
}

func nuevoClienteRed(t *testing.T, servicio *gimnasio.Servicio) *clienteRed {
	t.Helper()
	servidor := httptest.NewServer(NuevoServidor(servicio, nil))
	t.Cleanup(servidor.Close)
	return &clienteRed{
		base: servidor.URL,
		http: &http.Client{
			Timeout:   20 * time.Second,
			Transport: &http.Transport{MaxIdleConnsPerHost: 200},
		},
	}
}

// pedir envía una petición y devuelve el código y el cuerpo de la respuesta.
func (c *clienteRed) pedir(metodo, ruta string, cuerpo any) (int, []byte) {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, []byte(err.Error())
		}
		lector = bytes.NewReader(datos)
	}
	peticion, err := http.NewRequest(metodo, c.base+ruta, lector)
	if err != nil {
		return 0, []byte(err.Error())
	}
	respuesta, err := c.http.Do(peticion)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer respuesta.Body.Close()
	datos, _ := io.ReadAll(respuesta.Body)
	return respuesta.StatusCode, datos
}

// exigir falla la prueba si el código no es el esperado y decodifica la respuesta.
func (c *clienteRed) exigir(t *testing.T, esperado int, metodo, ruta string, cuerpo any, destino any) {
	t.Helper()
	codigo, datos := c.pedir(metodo, ruta, cuerpo)
	if codigo != esperado {
		t.Fatalf("%s %s: código %d, se esperaba %d\ncuerpo: %s", metodo, ruta, codigo, esperado, datos)
	}
	if destino != nil {
		if err := json.Unmarshal(datos, destino); err != nil {
			t.Fatalf("%s %s: JSON inválido: %v\ncuerpo: %s", metodo, ruta, err, datos)
		}
	}
}

// enParalelo lanza n goroutines que esperan una señal común y arrancan TODAS
// a la vez (barrera de salida), para que las solicitudes choquen de verdad.
// Devuelve cuando todas terminaron.
func enParalelo(n int, tarea func(i int)) {
	var (
		listas  sync.WaitGroup
		termino sync.WaitGroup
		salida  = make(chan struct{})
	)
	for i := 0; i < n; i++ {
		listas.Add(1)
		termino.Add(1)
		go func(i int) {
			defer termino.Done()
			listas.Done()
			<-salida // todas esperan aquí hasta que se abra la barrera
			tarea(i)
		}(i)
	}
	listas.Wait()
	close(salida)
	termino.Wait()
}

// contarCodigos cuenta cuántas veces apareció cada código de estado.
type contarCodigos struct {
	mu      sync.Mutex
	cuentas map[int]int
}

func nuevoContador() *contarCodigos { return &contarCodigos{cuentas: make(map[int]int)} }

func (c *contarCodigos) sumar(codigo int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cuentas[codigo]++
}

func (c *contarCodigos) de(codigo int) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cuentas[codigo]
}

// nil2Logger devuelve un logger que descarta todo, para pruebas del middleware.
func nil2Logger() *log.Logger { return log.New(io.Discard, "", 0) }
