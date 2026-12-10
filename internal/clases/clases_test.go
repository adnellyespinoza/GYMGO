package clases

import (
	"errors"
	"slices"
	"testing"
	"time"
)

var horario = time.Date(2026, time.December, 3, 18, 0, 0, 0, time.UTC)

// membresiasFalsas es un doble de prueba de ValidadorMembresia: los ids que
// están en el mapa tienen membresía vigente hasta la fecha indicada.
type membresiasFalsas map[int]time.Time

func (m membresiasFalsas) Vigente(idSocio int, fecha time.Time) bool {
	hasta, existe := m[idSocio]
	return existe && !fecha.After(hasta)
}

func TestNewClaseValidaDatos(t *testing.T) {
	if _, err := NewClase(1, " ", 10, horario); err == nil {
		t.Error("nombre vacío debía fallar")
	}
	if _, err := NewClase(1, "Yoga", 0, horario); err == nil {
		t.Error("cupo cero debía fallar")
	}
	c, err := NewClase(1, " Yoga ", 10, horario)
	if err != nil || c.Nombre() != "Yoga" || c.CuposDisponibles() != 10 {
		t.Errorf("clase válida falló: %v", err)
	}
}

func TestClaseReservarCancelar(t *testing.T) {
	c, _ := NewClase(1, "Spinning", 2, horario)

	if err := c.Reservar(10); err != nil {
		t.Fatal(err)
	}
	if err := c.Reservar(10); !errors.Is(err, ErrYaInscrito) {
		t.Errorf("reserva doble: llegó %v", err)
	}
	if err := c.Reservar(20); err != nil {
		t.Fatal(err)
	}
	if err := c.Reservar(30); !errors.Is(err, ErrCupoAgotado) {
		t.Errorf("sin cupo: llegó %v", err)
	}
	if c.CuposDisponibles() != 0 {
		t.Errorf("CuposDisponibles = %d", c.CuposDisponibles())
	}

	if err := c.Cancelar(99); !errors.Is(err, ErrSinReserva) {
		t.Errorf("cancelar sin reserva: llegó %v", err)
	}
	if err := c.Cancelar(10); err != nil {
		t.Fatal(err)
	}
	if got := c.Inscritos(); !slices.Equal(got, []int{20}) {
		t.Errorf("Inscritos = %v", got)
	}
}

// TestInscritosDevuelveCopia comprueba la encapsulación: modificar lo que
// devuelve Inscritos no debe alterar la clase.
func TestInscritosDevuelveCopia(t *testing.T) {
	c, _ := NewClase(1, "Yoga", 5, horario)
	c.Reservar(1)
	copia := c.Inscritos()
	copia[0] = 999
	if c.Inscritos()[0] != 1 {
		t.Error("modificar la copia alteró la clase: se rompió la encapsulación")
	}
}

func TestSetCupo(t *testing.T) {
	c, _ := NewClase(1, "Yoga", 3, horario)
	c.Reservar(1)
	c.Reservar(2)
	if err := c.SetCupo(1); !errors.Is(err, ErrCupoInsuficiente) {
		t.Errorf("cupo menor a inscritos: llegó %v", err)
	}
	if err := c.SetCupo(0); err == nil {
		t.Error("cupo cero debía fallar")
	}
	if err := c.SetCupo(5); err != nil || c.CupoMaximo() != 5 {
		t.Errorf("SetCupo(5) falló: %v", err)
	}
}

func TestAgendaReservarExigeMembresiaEnLaFechaDeLaClase(t *testing.T) {
	// El socio 1 tiene membresía hasta el 2 de diciembre: vence ANTES de la clase.
	// El socio 2 la tiene hasta fin de mes.
	a := NewAgenda(membresiasFalsas{
		1: time.Date(2026, time.December, 2, 23, 59, 0, 0, time.UTC),
		2: time.Date(2026, time.December, 31, 23, 59, 0, 0, time.UTC),
	})
	clase, err := a.Crear("Spinning", 1, horario)
	if err != nil {
		t.Fatal(err)
	}

	if err := a.Reservar(clase.ID(), 1); !errors.Is(err, ErrSinMembresiaVigente) {
		t.Errorf("membresía vencida el día de la clase: llegó %v", err)
	}
	if err := a.Reservar(clase.ID(), 99); !errors.Is(err, ErrSinMembresiaVigente) {
		t.Errorf("socio sin membresía: llegó %v", err)
	}
	if err := a.Reservar(clase.ID(), 2); err != nil {
		t.Fatalf("reserva válida falló: %v", err)
	}
	if err := a.Reservar(clase.ID(), 2); !errors.Is(err, ErrYaInscrito) {
		t.Errorf("reserva doble: llegó %v", err)
	}
	if err := a.Reservar(77, 2); !errors.Is(err, ErrClaseNoEncontrada) {
		t.Errorf("clase inexistente: llegó %v", err)
	}
	if err := a.Cancelar(clase.ID(), 2); err != nil {
		t.Errorf("cancelar falló: %v", err)
	}
}

func TestAgendaListarOrdenaPorHorario(t *testing.T) {
	a := NewAgenda(membresiasFalsas{})
	tarde, _ := a.Crear("Tarde", 5, horario.Add(3*time.Hour))
	temprano, _ := a.Crear("Temprano", 5, horario)
	lista := a.Listar()
	if len(lista) != 2 || lista[0].ID() != temprano.ID() || lista[1].ID() != tarde.ID() {
		t.Errorf("Listar debía ordenar por horario: %v", lista)
	}
}

func TestCupoTieneUnTope(t *testing.T) {
	if _, err := NewClase(1, "Infinita", 501, horario); err == nil {
		t.Error("un cupo de 501 debía rechazarse")
	}
	c, err := NewClase(1, "Llena", 500, horario)
	if err != nil {
		t.Fatalf("un cupo de 500 es válido: %v", err)
	}
	if err := c.SetCupo(501); err == nil || c.CupoMaximo() != 500 {
		t.Errorf("SetCupo(501) debía fallar sin cambiar el cupo: %v, cupo=%d", err, c.CupoMaximo())
	}
}
