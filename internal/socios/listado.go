package socios

import "sort"

// ListarTodos devuelve todos los socios, activos y dados de baja, ordenados
// por id. La API lo usa para el filtro «?estado=todos». Igual que
// ListarActivos, devuelve un slice nuevo en cada llamada.
func (r *Registro) ListarTodos() []*Socio {
	lista := make([]*Socio, 0, len(r.socios))
	for _, socio := range r.socios {
		lista = append(lista, socio)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
