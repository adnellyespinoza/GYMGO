package membresias

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ConsultaSocios es lo único que Gestor necesita saber del módulo de socios.
//
// Se define AQUÍ, del lado de quien la usa, y con un solo método. Así
// membresias no depende de la estructura interna de Registro y en las pruebas
// se puede reemplazar por un falso de tres líneas. Registro la cumple sin
// saber que existe esta interfaz.
type ConsultaSocios interface {
	EstaActivo(id int) bool
}

// Gestor administra el catálogo de planes y la membresía de cada socio.
//
// Estructuras de datos elegidas:
//   - planes:     map[nombre]Plan     → se busca por nombre al vender.
//   - membresias: map[idSocio]*Membresia → un socio tiene una sola membresía
//     a la vez, y se consulta en cada entrada al gimnasio, así que debe ser inmediato.
type Gestor struct {
	socios     ConsultaSocios
	planes     map[string]Plan
	membresias map[int]*Membresia
}

// NewGestor crea un gestor vacío que consulta a los socios a través de la interfaz.
func NewGestor(socios ConsultaSocios) *Gestor {
	return &Gestor{
		socios:     socios,
		planes:     make(map[string]Plan),
		membresias: make(map[int]*Membresia),
	}
}

// CrearPlan agrega un plan al catálogo.
func (g *Gestor) CrearPlan(nombre string, precio float64, duracionDias int) error {
	plan, err := NewPlan(nombre, precio, duracionDias)
	if err != nil {
		return fmt.Errorf("crear plan: %w", err)
	}
	if _, existe := g.planes[plan.nombre]; existe {
		return fmt.Errorf("crear plan %q: %w", plan.nombre, ErrPlanDuplicado)
	}
	g.planes[plan.nombre] = plan
	return nil
}

// Plan busca un plan por nombre (sin distinguir mayúsculas).
func (g *Gestor) Plan(nombre string) (Plan, error) {
	plan, existe := g.planes[strings.ToLower(strings.TrimSpace(nombre))]
	if !existe {
		return Plan{}, fmt.Errorf("buscar plan %q: %w", nombre, ErrPlanNoEncontrado)
	}
	return plan, nil
}

// ListarPlanes devuelve los planes ordenados por precio (del más barato al
// más caro). Devuelve un slice porque aquí sí importa el orden.
func (g *Gestor) ListarPlanes() []Plan {
	lista := make([]Plan, 0, len(g.planes))
	for _, plan := range g.planes {
		lista = append(lista, plan)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].precio < lista[j].precio })
	return lista
}

// Asignar contrata un plan para un socio desde la fecha de inicio. Si el
// socio ya tenía una membresía, se reemplaza por la nueva.
func (g *Gestor) Asignar(idSocio int, nombrePlan string, inicio time.Time) (*Membresia, error) {
	if !g.socios.EstaActivo(idSocio) {
		return nil, fmt.Errorf("asignar membresía al socio %d: %w", idSocio, ErrSocioNoDisponible)
	}
	plan, err := g.Plan(nombrePlan)
	if err != nil {
		return nil, fmt.Errorf("asignar membresía al socio %d: %w", idSocio, err)
	}
	membresia := NewMembresia(idSocio, plan, inicio)
	g.membresias[idSocio] = membresia
	return membresia, nil
}

// Membresia devuelve la membresía de un socio o ErrSinMembresia.
func (g *Gestor) Membresia(idSocio int) (*Membresia, error) {
	membresia, existe := g.membresias[idSocio]
	if !existe {
		return nil, fmt.Errorf("consultar membresía del socio %d: %w", idSocio, ErrSinMembresia)
	}
	return membresia, nil
}

// Renovar extiende la membresía de un socio un periodo más.
func (g *Gestor) Renovar(idSocio int, hoy time.Time) (*Membresia, error) {
	if !g.socios.EstaActivo(idSocio) {
		return nil, fmt.Errorf("renovar membresía del socio %d: %w", idSocio, ErrSocioNoDisponible)
	}
	membresia, err := g.Membresia(idSocio)
	if err != nil {
		return nil, err
	}
	membresia.Renovar(hoy)
	return membresia, nil
}

// Vigente responde si el socio puede usar el gimnasio en esa fecha: debe
// estar activo y tener una membresía que cubra la fecha. Los módulos de
// clases y asistencia dependen de este método (a través de su propia interfaz).
func (g *Gestor) Vigente(idSocio int, fecha time.Time) bool {
	if !g.socios.EstaActivo(idSocio) {
		return false
	}
	membresia, existe := g.membresias[idSocio]
	return existe && membresia.Vigente(fecha)
}
