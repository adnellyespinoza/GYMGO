package gimnasio

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gymgo/internal/clases"
	"gymgo/internal/membresias"
	"gymgo/internal/socios"
	"gymgo/internal/validacion"
)

var hoy = time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)

func nuevo(t testing.TB) *Servicio {
	t.Helper()
	s, err := NewServicio(func() time.Time { return hoy })
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func cedula(n int) string {
	base := fmt.Sprintf("09%07d", n)
	suma := 0
	for i := 0; i < 9; i++ {
		v := int(base[i] - '0')
		if i%2 == 0 {
			v *= 2
			if v > 9 {
				v -= 9
			}
		}
		suma += v
	}
	return fmt.Sprintf("%s%d", base, (10-suma%10)%10)
}

func socioNumero(t testing.TB, s *Servicio, n int) SocioDTO {
	t.Helper()
	socio, err := s.RegistrarSocio(fmt.Sprintf("Socio Numero %d", n), cedula(n), fmt.Sprintf("s%d@correo.com", n))
	if err != nil {
		t.Fatal(err)
	}
	return socio
}

func TestActualizarSocioEsAtomico(t *testing.T) {
	s := nuevo(t)
	socio := socioNumero(t, s, 1)

	nombre, correoMalo := "Nombre Nuevo", "malo"
	_, err := s.ActualizarSocio(socio.ID, &nombre, &correoMalo)
	var errCampo *validacion.ErrorCampo
	if !errors.As(err, &errCampo) || errCampo.Campo != "correo" {
		t.Fatalf("se esperaba ErrorCampo de correo, llegó %v", err)
	}
	actual, _ := s.ObtenerSocio(socio.ID)
	if actual.Nombre != socio.Nombre {
		t.Errorf("el nombre cambió (%q) a pesar de que el correo era inválido", actual.Nombre)
	}

	if _, err := s.ActualizarSocio(socio.ID, nil, nil); err == nil {
		t.Error("sin nombre ni correo debía fallar")
	}
	if _, err := s.ActualizarSocio(99, &nombre, nil); !errors.Is(err, socios.ErrNoEncontrado) {
		t.Errorf("socio inexistente: llegó %v", err)
	}
}

func TestCotizarConCadaPoliticaDeDescuento(t *testing.T) {
	s := nuevo(t)
	if _, err := s.CrearPlan("mensual", 30, 30); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		tipo       string
		porcentaje float64
		periodos   int
		total      float64
	}{
		{"", 0, 6, 180},
		{"NINGUNO", 0, 6, 180},
		{" permanencia ", 0, 6, 162},
		{"promocional", 25, 4, 90},
	}
	for _, c := range casos {
		cot, err := s.Cotizar("mensual", c.periodos, c.tipo, c.porcentaje)
		if err != nil || cot.Total != c.total {
			t.Errorf("Cotizar(%q): total=%v err=%v, se esperaba %v", c.tipo, cot.Total, err, c.total)
		}
	}
	if _, err := s.Cotizar("mensual", 1, "gratis", 0); err == nil {
		t.Error("una política desconocida debía fallar")
	}
	if _, err := s.Cotizar("mensual", 1, "promocional", 200); !errors.Is(err, membresias.ErrDescuentoInvalido) {
		t.Errorf("porcentaje fuera de rango: llegó %v", err)
	}
	if _, err := s.Cotizar("anual", 1, "", 0); !errors.Is(err, membresias.ErrPlanNoEncontrado) {
		t.Errorf("plan inexistente: llegó %v", err)
	}
}

func TestMetodosPagoRecorrenLaInterfaz(t *testing.T) {
	metodos := nuevo(t).MetodosPago()
	if len(metodos) != 3 || metodos[0].Nombre != "efectivo" || metodos[1].Nombre != "tarjeta" || metodos[2].Nombre != "transferencia" {
		t.Fatalf("deben venir ordenados por nombre: %+v", metodos)
	}
	if metodos[0].ComisionSobre100 != 0 || metodos[1].ComisionSobre100 != 3.5 || metodos[2].ComisionSobre100 != 0.5 {
		t.Errorf("comisiones inesperadas: %+v", metodos)
	}
}

func TestLasListasVaciasNoSonNil(t *testing.T) {
	s := nuevo(t)
	socioNumero(t, s, 1)
	pagos, err := s.PagosDeSocio(1)
	if err != nil || pagos == nil {
		t.Errorf("PagosDeSocio sin pagos debe ser una lista vacía no nil: %v %v", pagos, err)
	}
	if s.ListarSocios(false) == nil || s.ListarClases() == nil || s.ListarPlanes() == nil {
		t.Error("las listas vacías deben ser no nil para que el JSON muestre []")
	}
	asistencia, _ := s.Asistencias(1, time.Time{}, time.Time{})
	if asistencia.Visitas == nil {
		t.Error("Asistencias sin visitas debe ser una lista vacía no nil")
	}
	clase, _ := s.CrearClase("Yoga", 3, hoy)
	if clase.Inscritos == nil {
		t.Error("una clase sin inscritos debe tener una lista vacía no nil")
	}
}

func TestFechaCeroUsaElReloj(t *testing.T) {
	s := nuevo(t)
	socio := socioNumero(t, s, 1)
	if _, err := s.CrearPlan("mensual", 30, 30); err != nil {
		t.Fatal(err)
	}
	membresia, err := s.AsignarMembresia(socio.ID, "mensual", time.Time{})
	if err != nil || !membresia.Inicio.Equal(hoy) {
		t.Errorf("inicio = %v, err=%v", membresia.Inicio, err)
	}
	visita, err := s.RegistrarEntrada(socio.ID, time.Time{})
	if err != nil || !visita.Entrada.Equal(hoy) {
		t.Errorf("entrada = %v, err=%v", visita.Entrada, err)
	}
	pago, err := s.RegistrarPago(socio.ID, 30, "efectivo", time.Time{})
	if err != nil || !pago.Fecha.Equal(hoy) {
		t.Errorf("fecha del pago = %v, err=%v", pago.Fecha, err)
	}
}

// TestLosDTOSonCopias comprueba que modificar lo que devuelve el servicio no
// altera su estado interno (la garantía que permite soltar el candado).
func TestLosDTOSonCopias(t *testing.T) {
	s := nuevo(t)
	if _, err := s.CrearPlan("mensual", 30, 30); err != nil {
		t.Fatal(err)
	}
	socio := socioNumero(t, s, 1)
	if _, err := s.AsignarMembresia(socio.ID, "mensual", time.Time{}); err != nil {
		t.Fatal(err)
	}
	clase, _ := s.CrearClase("Yoga", 5, hoy.AddDate(0, 0, 1))
	reservada, err := s.ReservarCupo(clase.ID, socio.ID)
	if err != nil {
		t.Fatal(err)
	}

	reservada.Inscritos[0] = 999
	reservada.Nombre = "Alterado"
	otra, _ := s.ObtenerClase(clase.ID)
	if otra.Inscritos[0] != socio.ID || otra.Nombre != "Yoga" {
		t.Errorf("el servicio cambió por modificar una copia: %+v", otra)
	}
}

// TestServicioConcurrente prueba el servicio SIN HTTP: 200 goroutines compiten
// por 10 cupos. Con «go test -race» detecta cualquier acceso sin candado.
func TestServicioConcurrente(t *testing.T) {
	const (
		socios = 200
		cupo   = 10
	)
	s := nuevo(t)
	if _, err := s.CrearPlan("mensual", 30, 30); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= socios; i++ {
		socio := socioNumero(t, s, i)
		if _, err := s.AsignarMembresia(socio.ID, "mensual", time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	clase, err := s.CrearClase("Spinning", cupo, hoy.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}

	var exitos, llenas atomic.Int64
	var espera sync.WaitGroup
	for i := 1; i <= socios; i++ {
		espera.Add(1)
		go func(id int) {
			defer espera.Done()
			switch _, err := s.ReservarCupo(clase.ID, id); {
			case err == nil:
				exitos.Add(1)
			case errors.Is(err, clases.ErrCupoAgotado):
				llenas.Add(1)
			default:
				t.Errorf("error inesperado: %v", err)
			}
			// Lecturas mezcladas con las escrituras.
			s.ListarClases()
			s.ListarSocios(true)
			s.Ingresos(time.Time{}, time.Time{})
		}(i)
	}
	espera.Wait()

	if exitos.Load() != cupo || llenas.Load() != socios-cupo {
		t.Errorf("exitos=%d llenas=%d, se esperaba %d y %d", exitos.Load(), llenas.Load(), cupo, socios-cupo)
	}
	final, _ := s.ObtenerClase(clase.ID)
	if len(final.Inscritos) != cupo {
		t.Errorf("inscritos = %d", len(final.Inscritos))
	}
}
