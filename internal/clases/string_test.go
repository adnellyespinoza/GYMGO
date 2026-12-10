package clases

import (
	"strings"
	"testing"
)

func TestStringYSetNombreDeClase(t *testing.T) {
	c, _ := NewClase(2, "Yoga", 10, horario)
	c.Reservar(1)
	if got := c.String(); !strings.Contains(got, "#2") || !strings.Contains(got, "Yoga") || !strings.Contains(got, "1/10") {
		t.Errorf("String() = %q", got)
	}
	if err := c.SetNombre("  Pilates "); err != nil || c.Nombre() != "Pilates" {
		t.Errorf("SetNombre válido falló: %v, nombre=%q", err, c.Nombre())
	}
	if err := c.SetNombre("   "); err == nil || c.Nombre() != "Pilates" {
		t.Errorf("SetNombre vacío debía fallar y no cambiar el nombre: %v, nombre=%q", err, c.Nombre())
	}
}
