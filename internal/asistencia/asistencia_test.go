package asistencia

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var lunes = time.Date(2026, time.December, 7, 7, 0, 0, 0, time.UTC)

// membresiasFalsas: los socios del mapa tienen membresía vigente.
type membresiasFalsas map[int]bool

func (m membresiasFalsas) Vigente(idSocio int, _ time.Time) bool { return m[idSocio] }

func TestEntradaYSalida(t *testing.T) {
	c := NewControl(membresiasFalsas{1: true})

	visita, err := c.RegistrarEntrada(1, lunes)
	if err != nil || !visita.Abierta() || visita.Duracion() != 0 {
		t.Fatalf("entrada falló: %v", err)
	}
	if c.Presentes() != 1 {
		t.Errorf("Presentes = %d, se esperaba 1", c.Presentes())
	}

	if _, err := c.RegistrarEntrada(1, lunes.Add(time.Minute)); !errors.Is(err, ErrEntradaAbierta) {
		t.Errorf("doble entrada: llegó %v", err)
	}

	visita, err = c.RegistrarSalida(1, lunes.Add(90*time.Minute))
	if err != nil || visita.Abierta() || visita.Duracion() != 90*time.Minute {
		t.Fatalf("salida falló: %v, duración=%v", err, visita.Duracion())
	}
	if c.Presentes() != 0 {
		t.Errorf("Presentes = %d, se esperaba 0", c.Presentes())
	}
}

func TestErroresDeAcceso(t *testing.T) {
	c := NewControl(membresiasFalsas{1: true})

	if _, err := c.RegistrarEntrada(2, lunes); !errors.Is(err, ErrAccesoDenegado) {
		t.Errorf("sin membresía: llegó %v", err)
	}
	if _, err := c.RegistrarSalida(1, lunes); !errors.Is(err, ErrSinEntrada) {
		t.Errorf("salida sin entrada: llegó %v", err)
	}

	c.RegistrarEntrada(1, lunes)
	if _, err := c.RegistrarSalida(1, lunes.Add(-time.Hour)); !errors.Is(err, ErrSalidaAnterior) {
		t.Errorf("salida anterior: llegó %v", err)
	}
	// Tras el error la visita debe seguir abierta, para poder corregir la hora.
	if c.Presentes() != 1 {
		t.Error("la visita debía seguir abierta tras una salida inválida")
	}
}

func TestContarYHistorial(t *testing.T) {
	c := NewControl(membresiasFalsas{1: true})
	for dia := 0; dia < 3; dia++ {
		entrada := lunes.AddDate(0, 0, dia)
		c.RegistrarEntrada(1, entrada)
		c.RegistrarSalida(1, entrada.Add(time.Hour))
	}

	if n := c.Contar(1, lunes, lunes.AddDate(0, 0, 2)); n != 3 {
		t.Errorf("Contar(todas) = %d", n)
	}
	if n := c.Contar(1, lunes.AddDate(0, 0, 1), lunes.AddDate(0, 0, 1)); n != 1 {
		t.Errorf("Contar(un día) = %d", n)
	}
	if n := c.Contar(2, lunes, lunes.AddDate(0, 0, 5)); n != 0 {
		t.Errorf("Contar(otro socio) = %d", n)
	}

	historial := c.Historial(1)
	if len(historial) != 3 || !historial[0].Entrada().Before(historial[2].Entrada()) {
		t.Errorf("Historial incorrecto: %v", historial)
	}
	historial[0] = nil // modificar la copia no debe afectar al control
	if c.Historial(1)[0] == nil {
		t.Error("Historial devolvió el slice interno")
	}
}

func TestStringDeVisita(t *testing.T) {
	c := NewControl(membresiasFalsas{1: true})
	visita, _ := c.RegistrarEntrada(1, lunes)
	if got := visita.String(); !strings.Contains(got, "sigue dentro") {
		t.Errorf("visita abierta: %q", got)
	}
	c.RegistrarSalida(1, lunes.Add(45*time.Minute))
	if got := visita.String(); !strings.Contains(got, "45m") {
		t.Errorf("visita cerrada: %q", got)
	}
}
