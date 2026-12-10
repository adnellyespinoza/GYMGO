package socios

import "testing"

func TestListarTodosIncluyeLasBajasEnOrden(t *testing.T) {
	r := NewRegistro()
	r.Registrar("Ana Pérez", "1710034065", "ana@correo.com", fecha)
	r.Registrar("Luis Mora", "0901234567", "luis@correo.com", fecha)
	r.Registrar("Marta Vera", "1712345675", "marta@correo.com", fecha)
	if err := r.DarDeBaja(2); err != nil {
		t.Fatal(err)
	}

	todos := r.ListarTodos()
	if len(todos) != 3 || todos[0].ID() != 1 || todos[1].ID() != 2 || todos[2].ID() != 3 {
		t.Fatalf("ListarTodos debe devolver los 3 socios ordenados por id: %v", todos)
	}
	if todos[1].Activo() {
		t.Error("el socio 2 debe aparecer dado de baja")
	}
	if len(r.ListarActivos()) != 2 {
		t.Error("ListarActivos no debe incluir a los dados de baja")
	}
}
