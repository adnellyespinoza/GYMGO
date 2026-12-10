package socios

import (
	"strings"
	"testing"
)

func TestStringDeSocio(t *testing.T) {
	s, _ := NewSocio(3, "Ana Pérez", "1710034065", "ana@correo.com", fecha)
	if got := s.String(); !strings.Contains(got, "#3") || !strings.Contains(got, "Ana Pérez") || !strings.Contains(got, "activo") {
		t.Errorf("String() = %q", got)
	}
	s.DarDeBaja()
	if got := s.String(); !strings.Contains(got, "de baja") {
		t.Errorf("String() de un socio de baja = %q", got)
	}
}
