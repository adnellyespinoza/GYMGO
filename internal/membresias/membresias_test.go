package membresias

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var inicio = time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC)

// sociosFalsos es un doble de prueba de ConsultaSocios: no necesita el módulo
// socios completo, solo una lista de ids activos. Esto es posible porque
// Gestor depende de una interfaz y no de *socios.Registro.
type sociosFalsos map[int]bool

func (s sociosFalsos) EstaActivo(id int) bool { return s[id] }

func nuevoGestorDePrueba(t *testing.T) *Gestor {
	t.Helper()
	g := NewGestor(sociosFalsos{1: true, 2: false})
	if err := g.CrearPlan("Mensual", 30, 30); err != nil {
		t.Fatal(err)
	}
	if err := g.CrearPlan("Trimestral", 80, 90); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestNewPlanValidaDatos(t *testing.T) {
	if _, err := NewPlan("", 30, 30); err == nil {
		t.Error("nombre vacío debía fallar")
	}
	if _, err := NewPlan("x", 0, 30); err == nil {
		t.Error("precio cero debía fallar")
	}
	if _, err := NewPlan("x", 30, 0); err == nil {
		t.Error("duración cero debía fallar")
	}
	p, err := NewPlan("  Mensual ", 30, 30)
	if err != nil || p.Nombre() != "mensual" {
		t.Errorf("el nombre debía normalizarse: %v, %q", err, p.Nombre())
	}
}

// TestDescuentosPolimorficos recorre varias implementaciones de la misma
// interfaz con una sola tabla: eso es el polimorfismo en acción.
func TestDescuentosPolimorficos(t *testing.T) {
	estudiante, err := NewDescuentoPromocional("Estudiante", 20)
	if err != nil {
		t.Fatal(err)
	}
	plan, _ := NewPlan("mensual", 30, 30)

	casos := []struct {
		descuento Descuento
		periodos  int
		esperado  float64
	}{
		{SinDescuento{}, 6, 180},
		{nil, 6, 180}, // nil equivale a sin descuento
		{DescuentoPorPermanencia{}, 1, 30},
		{DescuentoPorPermanencia{}, 3, 85.5},
		{DescuentoPorPermanencia{}, 6, 162},
		{DescuentoPorPermanencia{}, 12, 306},
		{estudiante, 1, 24},
	}
	for _, c := range casos {
		got, err := plan.Cotizar(c.periodos, c.descuento)
		if err != nil || got != c.esperado {
			t.Errorf("Cotizar(%d, %v) = %v, %v; se esperaba %v", c.periodos, c.descuento, got, err, c.esperado)
		}
	}
	if _, err := plan.Cotizar(0, nil); err == nil {
		t.Error("Cotizar(0) debía fallar")
	}
	if _, err := NewDescuentoPromocional("x", 150); !errors.Is(err, ErrDescuentoInvalido) {
		t.Errorf("se esperaba ErrDescuentoInvalido, llegó %v", err)
	}
}

func TestMembresiaVigenciaYRenovacion(t *testing.T) {
	plan, _ := NewPlan("mensual", 30, 30)
	m := NewMembresia(1, plan, inicio)

	if !m.Vigente(inicio) || !m.Vigente(m.Fin()) {
		t.Error("el primer y el último día deben ser vigentes")
	}
	if m.Vigente(inicio.AddDate(0, 0, -1)) || m.Vigente(m.Fin().AddDate(0, 0, 1)) {
		t.Error("fuera del periodo no debe ser vigente")
	}
	if d := m.DiasRestantes(inicio.AddDate(0, 0, 10)); d != 20 {
		t.Errorf("DiasRestantes = %d, se esperaba 20", d)
	}

	// Renovar con la membresía vigente suma al final actual.
	finAnterior := m.Fin()
	m.Renovar(inicio.AddDate(0, 0, 10))
	if !m.Fin().Equal(finAnterior.AddDate(0, 0, 30)) {
		t.Errorf("la renovación vigente debía sumar 30 días al fin: %v", m.Fin())
	}

	// Renovar una vencida cuenta desde hoy.
	hoy := inicio.AddDate(0, 6, 0)
	m.Renovar(hoy)
	if !m.Fin().Equal(hoy.AddDate(0, 0, 30)) || !m.Vigente(hoy) {
		t.Errorf("la renovación vencida debía contar desde hoy: %v", m.Fin())
	}
	if m.DiasRestantes(hoy.AddDate(1, 0, 0)) != 0 {
		t.Error("DiasRestantes de una membresía vencida debe ser 0")
	}
}

func TestGestorAsignarYErrores(t *testing.T) {
	g := nuevoGestorDePrueba(t)

	if err := g.CrearPlan("mensual", 99, 30); !errors.Is(err, ErrPlanDuplicado) {
		t.Errorf("plan repetido: llegó %v", err)
	}
	if _, err := g.Asignar(1, "anual", inicio); !errors.Is(err, ErrPlanNoEncontrado) {
		t.Errorf("plan inexistente: llegó %v", err)
	}
	if _, err := g.Asignar(2, "mensual", inicio); !errors.Is(err, ErrSocioNoDisponible) {
		t.Errorf("socio inactivo: llegó %v", err)
	}
	if _, err := g.Asignar(99, "mensual", inicio); !errors.Is(err, ErrSocioNoDisponible) {
		t.Errorf("socio inexistente: llegó %v", err)
	}
	if _, err := g.Membresia(1); !errors.Is(err, ErrSinMembresia) {
		t.Errorf("sin membresía: llegó %v", err)
	}

	m, err := g.Asignar(1, "MENSUAL", inicio)
	if err != nil || m.Plan().Nombre() != "mensual" {
		t.Fatalf("Asignar falló: %v", err)
	}
	if !g.Vigente(1, inicio.AddDate(0, 0, 5)) || g.Vigente(1, inicio.AddDate(0, 0, 60)) {
		t.Error("Vigente devuelve valores incorrectos")
	}
	if g.Vigente(2, inicio) {
		t.Error("un socio inactivo nunca debe tener membresía vigente")
	}
}

func TestGestorRenovarYListarPlanes(t *testing.T) {
	g := nuevoGestorDePrueba(t)
	if _, err := g.Renovar(1, inicio); !errors.Is(err, ErrSinMembresia) {
		t.Errorf("renovar sin membresía: llegó %v", err)
	}
	g.Asignar(1, "mensual", inicio)
	m, err := g.Renovar(1, inicio.AddDate(0, 0, 5))
	if err != nil || !m.Fin().Equal(inicio.AddDate(0, 0, 60)) {
		t.Errorf("Renovar: %v, fin=%v", err, m.Fin())
	}

	planes := g.ListarPlanes()
	if len(planes) != 2 || planes[0].Nombre() != "mensual" || planes[1].Nombre() != "trimestral" {
		t.Errorf("ListarPlanes debía ordenar por precio: %v", planes)
	}
}

func TestStringDeMembresia(t *testing.T) {
	plan, _ := NewPlan("mensual", 30, 30)
	got := NewMembresia(4, plan, inicio).String()
	for _, esperado := range []string{"mensual", "#4", "01/12/2026", "31/12/2026"} {
		if !strings.Contains(got, esperado) {
			t.Errorf("String() = %q no contiene %q", got, esperado)
		}
	}
}
