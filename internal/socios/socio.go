// Package socios modela a los socios del gimnasio y mantiene su registro.
//
// Socio es la entidad (un struct con campos privados) y Registro es el
// contenedor que la guarda y la busca. Fuera del paquete solo se puede leer
// un socio con sus métodos de acceso y modificarlo con sus setters, que
// validan antes de cambiar nada.
package socios

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gymgo/internal/validacion"
)

// Errores del módulo. Son variables para poder compararlos con errors.Is
// aunque otro paquete los haya envuelto con fmt.Errorf("...: %w", err).
var (
	ErrNoEncontrado    = errors.New("socio no encontrado")
	ErrCedulaDuplicada = errors.New("ya existe un socio con esa cédula")
	ErrSocioInactivo   = errors.New("el socio está dado de baja")
	ErrYaActivo        = errors.New("el socio ya está activo")
)

// Socio es una persona inscrita en el gimnasio.
//
// Todos los campos son privados (minúscula inicial) para que ningún otro
// paquete pueda dejar a un socio con datos inválidos, por ejemplo un correo
// sin formato. Los datos se leen con ID(), Nombre()… y se cambian con SetX.
type Socio struct {
	id        int
	nombre    string
	cedula    string
	correo    string
	activo    bool
	fechaAlta time.Time
}

// NewSocio crea un socio activo validando todos sus datos.
// La cédula no tiene setter: identifica a la persona y no cambia.
func NewSocio(id int, nombre, cedula, correo string, fechaAlta time.Time) (*Socio, error) {
	if err := validacion.ValidarEnteroPositivo("id", id); err != nil {
		return nil, err
	}
	if err := validacion.ValidarNombre(nombre); err != nil {
		return nil, err
	}
	if err := validacion.ValidarCedula(cedula); err != nil {
		return nil, err
	}
	if err := validacion.ValidarCorreo(correo); err != nil {
		return nil, err
	}
	return &Socio{
		id:        id,
		nombre:    strings.TrimSpace(nombre),
		cedula:    cedula,
		correo:    strings.TrimSpace(correo),
		activo:    true,
		fechaAlta: fechaAlta,
	}, nil
}

// ID devuelve el identificador del socio.
func (s *Socio) ID() int { return s.id }

// Nombre devuelve el nombre del socio.
func (s *Socio) Nombre() string { return s.nombre }

// Cedula devuelve la cédula del socio.
func (s *Socio) Cedula() string { return s.cedula }

// Correo devuelve el correo del socio.
func (s *Socio) Correo() string { return s.correo }

// Activo indica si el socio no está dado de baja.
func (s *Socio) Activo() bool { return s.activo }

// FechaAlta devuelve la fecha en que se registró el socio.
func (s *Socio) FechaAlta() time.Time { return s.fechaAlta }

// SetNombre cambia el nombre. Usa receptor puntero porque modifica al socio,
// y valida antes de asignar: si falla, el socio queda como estaba.
func (s *Socio) SetNombre(nombre string) error {
	if err := validacion.ValidarNombre(nombre); err != nil {
		return err
	}
	s.nombre = strings.TrimSpace(nombre)
	return nil
}

// SetCorreo cambia el correo con la misma regla que NewSocio.
func (s *Socio) SetCorreo(correo string) error {
	if err := validacion.ValidarCorreo(correo); err != nil {
		return err
	}
	s.correo = strings.TrimSpace(correo)
	return nil
}

// DarDeBaja marca al socio como inactivo. No se borra: se conserva su
// historial de pagos y asistencias.
func (s *Socio) DarDeBaja() error {
	if !s.activo {
		return ErrSocioInactivo
	}
	s.activo = false
	return nil
}

// Reactivar vuelve a activar a un socio dado de baja.
func (s *Socio) Reactivar() error {
	if s.activo {
		return ErrYaActivo
	}
	s.activo = true
	return nil
}

// String permite imprimir un socio directamente con fmt.Println.
func (s *Socio) String() string {
	estado := "activo"
	if !s.activo {
		estado = "de baja"
	}
	return fmt.Sprintf("Socio #%d %s (%s)", s.id, s.nombre, estado)
}
