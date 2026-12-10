package socios

import (
	"errors"
	"testing"
	"time"

	"gymgo/internal/validacion"
)

var fecha = time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC)

func TestNewSocioValidaDatos(t *testing.T) {
	casos := []struct {
		nombre, cedula, correo string
		campoEsperado          string // vacío = debe ser válido
	}{
		{"Ana Pérez", "1710034065", "ana@correo.com", ""},
		{"Al", "1710034065", "ana@correo.com", "nombre"},
		{"Ana Pérez", "1710034066", "ana@correo.com", "cédula"},
		{"Ana Pérez", "1710034065", "ana-correo", "correo"},
	}
	for _, c := range casos {
		_, err := NewSocio(1, c.nombre, c.cedula, c.correo, fecha)
		if c.campoEsperado == "" {
			if err != nil {
				t.Errorf("%q: no se esperaba error: %v", c.nombre, err)
			}
			continue
		}
		var errCampo *validacion.ErrorCampo
		if !errors.As(err, &errCampo) || errCampo.Campo != c.campoEsperado {
			t.Errorf("%q: se esperaba ErrorCampo de %q, llegó %v", c.nombre, c.campoEsperado, err)
		}
	}
}

func TestSettersValidanYNoCambianSiFallan(t *testing.T) {
	s, _ := NewSocio(1, "Ana Pérez", "1710034065", "ana@correo.com", fecha)

	if err := s.SetCorreo("invalido"); err == nil {
		t.Fatal("SetCorreo debía fallar con un correo inválido")
	}
	if s.Correo() != "ana@correo.com" {
		t.Errorf("el correo cambió a pesar del error: %q", s.Correo())
	}
	if err := s.SetCorreo("  nuevo@correo.com "); err != nil || s.Correo() != "nuevo@correo.com" {
		t.Errorf("SetCorreo válido falló: %v, correo=%q", err, s.Correo())
	}
	if err := s.SetNombre("X"); err == nil {
		t.Error("SetNombre debía fallar con un nombre corto")
	}
}

func TestBajaYReactivacion(t *testing.T) {
	s, _ := NewSocio(1, "Ana Pérez", "1710034065", "ana@correo.com", fecha)
	if err := s.DarDeBaja(); err != nil || s.Activo() {
		t.Fatalf("DarDeBaja falló: %v, activo=%v", err, s.Activo())
	}
	if err := s.DarDeBaja(); !errors.Is(err, ErrSocioInactivo) {
		t.Errorf("segunda baja: se esperaba ErrSocioInactivo, llegó %v", err)
	}
	if err := s.Reactivar(); err != nil || !s.Activo() {
		t.Fatalf("Reactivar falló: %v", err)
	}
	if err := s.Reactivar(); !errors.Is(err, ErrYaActivo) {
		t.Errorf("se esperaba ErrYaActivo, llegó %v", err)
	}
}

func TestRegistroRegistrarYBuscar(t *testing.T) {
	r := NewRegistro()
	ana, err := r.Registrar("Ana Pérez", "1710034065", "ana@correo.com", fecha)
	if err != nil || ana.ID() != 1 {
		t.Fatalf("registrar: %v, id=%d", err, ana.ID())
	}

	if _, err := r.Registrar("Otra Ana", "1710034065", "otra@correo.com", fecha); !errors.Is(err, ErrCedulaDuplicada) {
		t.Errorf("cédula repetida: se esperaba ErrCedulaDuplicada, llegó %v", err)
	}
	// Un intento fallido no debe consumir un id.
	luis, err := r.Registrar("Luis Mora", "0901234567", "luis@correo.com", fecha)
	if err != nil || luis.ID() != 2 {
		t.Fatalf("el id debía ser 2 tras el intento fallido: %v, id=%d", err, luis.ID())
	}

	if _, err := r.Buscar(99); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("Buscar(99): se esperaba ErrNoEncontrado, llegó %v", err)
	}
	if s, err := r.BuscarPorCedula("0901234567"); err != nil || s.ID() != 2 {
		t.Errorf("BuscarPorCedula: %v", err)
	}
}

func TestEstaActivoYListarActivos(t *testing.T) {
	r := NewRegistro()
	r.Registrar("Ana Pérez", "1710034065", "ana@correo.com", fecha)
	r.Registrar("Luis Mora", "0901234567", "luis@correo.com", fecha)
	r.Registrar("Marta Vera", "1712345675", "marta@correo.com", fecha)

	if err := r.DarDeBaja(2); err != nil {
		t.Fatal(err)
	}
	if r.EstaActivo(2) || !r.EstaActivo(1) || r.EstaActivo(99) {
		t.Error("EstaActivo devuelve valores incorrectos")
	}
	activos := r.ListarActivos()
	if len(activos) != 2 || activos[0].ID() != 1 || activos[1].ID() != 3 {
		t.Errorf("ListarActivos incorrecto: %v", activos)
	}
	if r.Total() != 3 {
		t.Errorf("Total = %d, se esperaba 3 (la baja no borra)", r.Total())
	}
}
