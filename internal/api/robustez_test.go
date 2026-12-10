package api

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gymgo/internal/gimnasio"
)

// Pruebas de regresión de la ronda de robustez: cada una reproduce una entrada
// hostil que, antes de la corrección, el sistema aceptaba o respondía mal
// (ver docs/ERRORES.md, errores E3 a E6).

// E3: periodos gigantes desbordaban un entero y la cotización salía mal sin avisar.
func TestRobustez_CotizarConPeriodosFueraDeRango(t *testing.T) {
	c := nuevoCliente(t)
	c.crearPlan("mensual", 30, 30)

	for _, ruta := range []string{
		"/planes/mensual/cotizacion?periodos=9223372036854775807&descuento=permanencia",
		"/planes/mensual/cotizacion?periodos=121",
		"/planes/mensual/cotizacion?periodos=-5",
	} {
		if e := c.error("GET", ruta, nil, http.StatusBadRequest); e.Campo != "periodos" {
			t.Errorf("%s: campo = %q, se esperaba periodos", ruta, e.Campo)
		}
	}
	var cotizacion gimnasio.CotizacionDTO
	c.exigir(http.StatusOK, "GET", "/planes/mensual/cotizacion?periodos=120&descuento=permanencia", nil, &cotizacion)
	if cotizacion.Total != 3060 { // 120 × 30 = 3600, con 15 % de descuento
		t.Errorf("el límite (120 periodos) debe seguir funcionando y aplicar el descuento: %+v", cotizacion)
	}
}

// E4: dos pagos enormes sumaban +Inf y el reporte respondía 200 con el cuerpo vacío.
func TestRobustez_PagoConMontoFueraDeRango(t *testing.T) {
	c := nuevoCliente(t)
	c.crearSocio(1)

	for _, monto := range []float64{1.7e308, 100000.01, math.MaxFloat64} {
		if e := c.error("POST", "/pagos", map[string]any{"socio_id": 1, "monto": monto, "metodo": "efectivo"}, http.StatusBadRequest); e.Campo != "monto" {
			t.Errorf("monto %v: campo = %q", monto, e.Campo)
		}
	}
	// El tope exacto sí se acepta, y el reporte sigue siendo un JSON válido.
	c.exigir(http.StatusCreated, "POST", "/pagos", map[string]any{"socio_id": 1, "monto": 100000, "metodo": "efectivo"}, nil)
	respuesta := c.llamar("GET", "/reportes/ingresos", nil)
	var ingresos gimnasio.IngresosDTO
	if respuesta.Code != http.StatusOK || json.Unmarshal(respuesta.Body.Bytes(), &ingresos) != nil || ingresos.Total != 100000 {
		t.Errorf("el reporte debe ser JSON válido con total 100000: código %d, cuerpo %q", respuesta.Code, respuesta.Body.String())
	}
}

// E5: se aceptaban planes con precio 1e300 y duración de 9,2 trillones de días.
func TestRobustez_PlanFueraDeRango(t *testing.T) {
	c := nuevoCliente(t)

	casos := []struct {
		nombre string
		cuerpo map[string]any
		campo  string
	}{
		{"precio astronómico", map[string]any{"nombre": "a", "precio": 1e300, "duracion_dias": 30}, "precio"},
		{"precio sobre el tope", map[string]any{"nombre": "a", "precio": 100000.01, "duracion_dias": 30}, "precio"},
		{"duración astronómica", map[string]any{"nombre": "a", "precio": 10, "duracion_dias": math.MaxInt64}, "duración (días)"},
		{"duración sobre el tope", map[string]any{"nombre": "a", "precio": 10, "duracion_dias": 3651}, "duración (días)"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			c.t = t
			if e := c.error("POST", "/planes", caso.cuerpo, http.StatusBadRequest); e.Campo != caso.campo {
				t.Errorf("campo = %q, se esperaba %q", e.Campo, caso.campo)
			}
		})
	}
	c.t = t
	c.exigir(http.StatusCreated, "POST", "/planes", map[string]any{"nombre": "maximo", "precio": 100000, "duracion_dias": 3650}, nil)
}

// E6: se aceptaban clases con un cupo de 9,2 trillones.
func TestRobustez_ClaseConCupoFueraDeRango(t *testing.T) {
	c := nuevoCliente(t)
	for _, cupo := range []int{math.MaxInt64, 501, -1} {
		if e := c.error("POST", "/clases", map[string]any{"nombre": "Infinita", "cupo": cupo, "horario": "2026-12-20T18:00"}, http.StatusBadRequest); e.Campo != "cupo" {
			t.Errorf("cupo %d: campo = %q", cupo, e.Campo)
		}
	}
	c.exigir(http.StatusCreated, "POST", "/clases", map[string]any{"nombre": "Llena", "cupo": 500, "horario": "2026-12-20T18:00"}, nil)
}

// Defensa en profundidad (E4): aunque algún día se colara un valor que JSON no
// puede representar, el cliente debe recibir un 500 claro y NUNCA un 200 vacío.
func TestRobustez_ResponderNuncaDevuelveExitoConCuerpoVacio(t *testing.T) {
	respuesta := httptest.NewRecorder()
	responder(respuesta, http.StatusOK, map[string]float64{"total": math.Inf(1)})

	if respuesta.Code != http.StatusInternalServerError {
		t.Errorf("código = %d, se esperaba 500", respuesta.Code)
	}
	var cuerpo respuestaError
	if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil || cuerpo.Error == "" {
		t.Errorf("el cuerpo debe ser un JSON de error: %q (%v)", respuesta.Body.String(), err)
	}
	if strings.Contains(respuesta.Body.String(), "Inf") {
		t.Error("no debe filtrar detalles internos")
	}

	normal := httptest.NewRecorder()
	responder(normal, http.StatusCreated, map[string]int{"id": 1})
	if normal.Code != http.StatusCreated || strings.TrimSpace(normal.Body.String()) != `{"id":1}` {
		t.Errorf("una respuesta normal no debe cambiar: %d %q", normal.Code, normal.Body.String())
	}
}
