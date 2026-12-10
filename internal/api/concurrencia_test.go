package api

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"testing"

	"gymgo/internal/gimnasio"
)

// Pruebas de concurrencia. Usan un servidor HTTP REAL (httptest.NewServer) y
// lanzan muchas solicitudes SIMULTÁNEAS con una barrera de salida, para que
// choquen de verdad. Deben ejecutarse con el detector de carreras:
//
//	go test -race ./internal/api
//
// Cada prueba comprueba una garantía concreta del sistema bajo carga.

// preparar crea el servicio, el servidor de red y el plan mensual.
func preparar(t *testing.T) (*gimnasio.Servicio, *clienteRed) {
	t.Helper()
	servicio := servicioDePrueba(t)
	red := nuevoClienteRed(t, servicio)
	red.exigir(t, http.StatusCreated, "POST", "/planes", map[string]any{"nombre": "mensual", "precio": 30, "duracion_dias": 30}, nil)
	return servicio, red
}

// Garantía 1: 100 altas simultáneas con cédulas distintas crean 100 socios, con
// ids únicos y sin huecos.
func TestConcurrencia_AltasSimultaneasNoPierdenNiRepitenSocios(t *testing.T) {
	const n = 100
	_, red := preparar(t)

	var (
		mu  sync.Mutex
		ids = make([]int, 0, n)
	)
	codigos := nuevoContador()
	enParalelo(n, func(i int) {
		codigo, cuerpo := red.pedir("POST", "/socios", map[string]string{
			"nombre": fmt.Sprintf("Socio Numero %d", i), "cedula": cedulaNumero(i), "correo": fmt.Sprintf("s%d@correo.com", i),
		})
		codigos.sumar(codigo)
		var socio gimnasio.SocioDTO
		if codigo == http.StatusCreated && json.Unmarshal(cuerpo, &socio) == nil {
			mu.Lock()
			ids = append(ids, socio.ID)
			mu.Unlock()
		}
	})

	if codigos.de(http.StatusCreated) != n {
		t.Fatalf("se esperaban %d altas (201), hubo %d; cuentas: %v", n, codigos.de(http.StatusCreated), codigos.cuentas)
	}
	sort.Ints(ids)
	for i, id := range ids {
		if id != i+1 {
			t.Fatalf("los ids deben ser 1..%d sin repetir ni saltar; en la posición %d hay %d", n, i, id)
		}
	}
	var lista []gimnasio.SocioDTO
	red.exigir(t, http.StatusOK, "GET", "/socios", nil, &lista)
	if len(lista) != n {
		t.Errorf("la lista tiene %d socios, se esperaban %d", len(lista), n)
	}
}

// Garantía 2: si 50 solicitudes intentan registrar la MISMA cédula a la vez,
// exactamente una tiene éxito. Sin candado, varias pasarían la verificación
// «¿ya existe?» antes de que la primera guardara.
func TestConcurrencia_LaMismaCedulaSoloSeRegistraUnaVez(t *testing.T) {
	const n = 50
	_, red := preparar(t)

	codigos := nuevoContador()
	enParalelo(n, func(i int) {
		codigo, _ := red.pedir("POST", "/socios", map[string]string{
			"nombre": fmt.Sprintf("Intento Numero %d", i), "cedula": cedulaNumero(7), "correo": fmt.Sprintf("i%d@correo.com", i),
		})
		codigos.sumar(codigo)
	})

	if codigos.de(http.StatusCreated) != 1 || codigos.de(http.StatusConflict) != n-1 {
		t.Fatalf("se esperaba 1×201 y %d×409; cuentas: %v", n-1, codigos.cuentas)
	}
	var lista []gimnasio.SocioDTO
	red.exigir(t, http.StatusOK, "GET", "/socios?estado=todos", nil, &lista)
	if len(lista) != 1 {
		t.Errorf("debe existir un único socio, hay %d", len(lista))
	}
}

// Garantía 3: una clase NUNCA se sobrevende. 60 socios reservan a la vez una
// clase de 5 cupos: exactamente 5 lo logran y 55 reciben «sin cupos».
func TestConcurrencia_LasReservasNoSobrevendenElCupo(t *testing.T) {
	const (
		socios = 60
		cupo   = 5
	)
	_, red := preparar(t)
	for i := 1; i <= socios; i++ {
		var socio gimnasio.SocioDTO
		red.exigir(t, http.StatusCreated, "POST", "/socios", map[string]string{
			"nombre": fmt.Sprintf("Socio Numero %d", i), "cedula": cedulaNumero(i), "correo": fmt.Sprintf("s%d@correo.com", i),
		}, &socio)
		red.exigir(t, http.StatusCreated, "POST", fmt.Sprintf("/socios/%d/membresia", socio.ID), map[string]string{"plan": "mensual"}, nil)
	}
	var clase gimnasio.ClaseDTO
	red.exigir(t, http.StatusCreated, "POST", "/clases", map[string]any{"nombre": "Spinning", "cupo": cupo, "horario": "2026-12-09T18:00:00Z"}, &clase)

	codigos := nuevoContador()
	enParalelo(socios, func(i int) {
		codigo, _ := red.pedir("POST", fmt.Sprintf("/clases/%d/reservas", clase.ID), map[string]int{"socio_id": i + 1})
		codigos.sumar(codigo)
	})

	if codigos.de(http.StatusCreated) != cupo || codigos.de(http.StatusConflict) != socios-cupo {
		t.Fatalf("se esperaba %d×201 y %d×409; cuentas: %v", cupo, socios-cupo, codigos.cuentas)
	}
	red.exigir(t, http.StatusOK, "GET", fmt.Sprintf("/clases/%d", clase.ID), nil, &clase)
	if len(clase.Inscritos) != cupo || clase.CuposDisponibles != 0 {
		t.Errorf("la clase debe quedar con %d inscritos y 0 cupos libres: %+v", cupo, clase)
	}
	vistos := map[int]bool{}
	for _, id := range clase.Inscritos {
		if vistos[id] {
			t.Errorf("el socio %d aparece inscrito dos veces", id)
		}
		vistos[id] = true
	}
}

// Garantía 4: si el MISMO socio manda 30 entradas simultáneas, solo una cuenta.
func TestConcurrencia_UnSocioNoPuedeTenerDosEntradasAbiertas(t *testing.T) {
	const n = 30
	_, red := preparar(t)
	red.exigir(t, http.StatusCreated, "POST", "/socios", map[string]string{"nombre": "Ana Pérez", "cedula": cedulaNumero(1), "correo": "ana@correo.com"}, nil)
	red.exigir(t, http.StatusCreated, "POST", "/socios/1/membresia", map[string]string{"plan": "mensual"}, nil)

	codigos := nuevoContador()
	enParalelo(n, func(int) {
		codigo, _ := red.pedir("POST", "/socios/1/entrada", nil)
		codigos.sumar(codigo)
	})

	if codigos.de(http.StatusCreated) != 1 || codigos.de(http.StatusConflict) != n-1 {
		t.Fatalf("se esperaba 1×201 y %d×409; cuentas: %v", n-1, codigos.cuentas)
	}
	var asistencia gimnasio.AsistenciaDTO
	red.exigir(t, http.StatusOK, "GET", "/socios/1/asistencias", nil, &asistencia)
	if asistencia.Total != 1 {
		t.Errorf("debe haber una sola visita, hay %d", asistencia.Total)
	}
}

// Garantía 5: 100 pagos simultáneos no pierden ni repiten ningún cobro: los
// números de pago son 1..100 y el total cobrado es exactamente la suma.
func TestConcurrencia_LosPagosSimultaneosSeSumanSinPerderNinguno(t *testing.T) {
	const n = 100
	_, red := preparar(t)
	red.exigir(t, http.StatusCreated, "POST", "/socios", map[string]string{"nombre": "Ana Pérez", "cedula": cedulaNumero(1), "correo": "ana@correo.com"}, nil)

	var (
		mu  sync.Mutex
		ids = make([]int, 0, n)
	)
	codigos := nuevoContador()
	enParalelo(n, func(int) {
		codigo, cuerpo := red.pedir("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 10, "metodo": "efectivo", "fecha": "2026-12-08"})
		codigos.sumar(codigo)
		var pago gimnasio.PagoDTO
		if codigo == http.StatusCreated && json.Unmarshal(cuerpo, &pago) == nil {
			mu.Lock()
			ids = append(ids, pago.ID)
			mu.Unlock()
		}
	})

	if codigos.de(http.StatusCreated) != n {
		t.Fatalf("se esperaban %d pagos (201); cuentas: %v", n, codigos.cuentas)
	}
	sort.Ints(ids)
	for i, id := range ids {
		if id != i+1 {
			t.Fatalf("los números de pago deben ser 1..%d; en la posición %d hay %d", n, i, id)
		}
	}
	var ingresos gimnasio.IngresosDTO
	red.exigir(t, http.StatusOK, "GET", "/reportes/ingresos", nil, &ingresos)
	if ingresos.Total != 1000 {
		t.Errorf("el total debe ser exactamente 1000, es %v", ingresos.Total)
	}
	var historial []gimnasio.PagoDTO
	red.exigir(t, http.StatusOK, "GET", "/socios/1/pagos", nil, &historial)
	if len(historial) != n {
		t.Errorf("el historial tiene %d pagos, se esperaban %d", len(historial), n)
	}
}

// Garantía 6: lecturas y escrituras MEZCLADAS no provocan errores del servidor
// ni datos corruptos. Escritores registran y cobran mientras lectores listan y
// piden reportes; con -race, cualquier acceso sin candado haría fallar la prueba.
func TestConcurrencia_LecturasYEscriturasMezcladas(t *testing.T) {
	const escritores = 40
	_, red := preparar(t)
	red.exigir(t, http.StatusCreated, "POST", "/socios", map[string]string{"nombre": "Base Socio", "cedula": cedulaNumero(900000), "correo": "base@correo.com"}, nil)

	var errores500 atomic.Int64
	registrar := func(codigo int) {
		if codigo >= 500 || codigo == 0 {
			errores500.Add(1)
		}
	}

	enParalelo(escritores*3, func(i int) {
		switch i % 3 {
		case 0: // escritor: registra un socio
			codigo, _ := red.pedir("POST", "/socios", map[string]string{
				"nombre": fmt.Sprintf("Socio Numero %d", i), "cedula": cedulaNumero(i + 1), "correo": fmt.Sprintf("s%d@correo.com", i),
			})
			registrar(codigo)
		case 1: // escritor: cobra un pago
			codigo, _ := red.pedir("POST", "/pagos", map[string]any{"socio_id": 1, "monto": 5, "metodo": "tarjeta"})
			registrar(codigo)
		default: // lector: lista, consulta y pide reportes
			for _, ruta := range []string{"/socios", "/planes", "/clases", "/reportes/ingresos", "/socios/1/pagos", "/asistencia/presentes"} {
				codigo, _ := red.pedir("GET", ruta, nil)
				registrar(codigo)
			}
		}
	})

	if errores500.Load() != 0 {
		t.Fatalf("hubo %d respuestas 5xx o fallos de conexión bajo carga mixta", errores500.Load())
	}
	var socios []gimnasio.SocioDTO
	red.exigir(t, http.StatusOK, "GET", "/socios", nil, &socios)
	if len(socios) != 1+escritores { // el socio base + uno por cada escritor de tipo 0
		t.Errorf("hay %d socios, se esperaban %d", len(socios), 1+escritores)
	}
	var ingresos gimnasio.IngresosDTO
	red.exigir(t, http.StatusOK, "GET", "/reportes/ingresos", nil, &ingresos)
	if math.Abs(ingresos.Total-float64(escritores)*5.175) > 0.005 { // 40 pagos de $5 con 3,5 % de comisión
		t.Errorf("ingresos = %v, se esperaba %v", ingresos.Total, float64(escritores)*5.175)
	}
}
