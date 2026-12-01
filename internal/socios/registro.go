package socios

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Registro guarda a todos los socios del gimnasio.
//
// Usa dos mapas porque se busca por dos claves distintas y ambas búsquedas
// deben ser inmediatas:
//   - socios:      id     -> *Socio (para consultar, dar de baja, reservar…)
//   - idPorCedula: cédula -> id     (para impedir cédulas repetidas al registrar)
//
// Un slice habría obligado a recorrer todos los socios en cada búsqueda.
// El orden solo importa al listar, y ahí se construye un slice ordenado.
type Registro struct {
	socios      map[int]*Socio
	idPorCedula map[string]int
	siguienteID int
}

// NewRegistro crea un registro vacío. Los ids empiezan en 1.
func NewRegistro() *Registro {
	return &Registro{
		socios:      make(map[int]*Socio),
		idPorCedula: make(map[string]int),
		siguienteID: 1,
	}
}

// Registrar da de alta a un socio nuevo. El id solo avanza si el alta
// tuvo éxito, así que un intento fallido no deja huecos en la numeración.
func (r *Registro) Registrar(nombre, cedula, correo string, fecha time.Time) (*Socio, error) {
	socio, err := NewSocio(r.siguienteID, nombre, cedula, correo, fecha)
	if err != nil {
		return nil, fmt.Errorf("registrar socio: %w", err)
	}
	if _, existe := r.idPorCedula[socio.cedula]; existe {
		return nil, fmt.Errorf("registrar socio con cédula %s: %w", socio.cedula, ErrCedulaDuplicada)
	}

	r.socios[socio.id] = socio
	r.idPorCedula[socio.cedula] = socio.id
	r.siguienteID++
	return socio, nil
}

// Buscar devuelve el socio con ese id o ErrNoEncontrado.
func (r *Registro) Buscar(id int) (*Socio, error) {
	socio, existe := r.socios[id]
	if !existe {
		return nil, fmt.Errorf("buscar socio %d: %w", id, ErrNoEncontrado)
	}
	return socio, nil
}

// BuscarPorCedula devuelve el socio con esa cédula o ErrNoEncontrado.
func (r *Registro) BuscarPorCedula(cedula string) (*Socio, error) {
	id, existe := r.idPorCedula[strings.TrimSpace(cedula)]
	if !existe {
		return nil, fmt.Errorf("buscar socio con cédula %s: %w", cedula, ErrNoEncontrado)
	}
	return r.socios[id], nil
}

// EstaActivo indica si existe un socio con ese id y no está dado de baja.
// Los demás módulos lo usan a través de una interfaz mínima.
func (r *Registro) EstaActivo(id int) bool {
	socio, existe := r.socios[id]
	return existe && socio.activo
}

// DarDeBaja da de baja al socio con ese id.
func (r *Registro) DarDeBaja(id int) error {
	socio, err := r.Buscar(id)
	if err != nil {
		return err
	}
	if err := socio.DarDeBaja(); err != nil {
		return fmt.Errorf("dar de baja al socio %d: %w", id, err)
	}
	return nil
}

// ListarActivos devuelve los socios activos ordenados por id. Se devuelve un
// slice nuevo en cada llamada para que quien lo reciba no pueda alterar el
// contenido interno del registro.
func (r *Registro) ListarActivos() []*Socio {
	lista := make([]*Socio, 0, len(r.socios))
	for _, socio := range r.socios {
		if socio.activo {
			lista = append(lista, socio)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}

// Total devuelve cuántos socios hay registrados, activos o no.
func (r *Registro) Total() int { return len(r.socios) }
