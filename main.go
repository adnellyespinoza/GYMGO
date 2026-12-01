// GymGo — Sistema de gestión de gimnasio (Aprendizaje Autónomo 2).
//
// Este programa arma el sistema conectando los módulos y recorre sus
// funcionalidades: socios, planes y membresías, pagos, clases, asistencia y
// reportes. Al final provoca errores a propósito para mostrar cómo se manejan.
//
// Cómo se conectan las piezas (cada flecha es una interfaz pequeña, no un tipo concreto):
//
//	socios.Registro ──► membresias.Gestor ──► clases.Agenda
//	       │                     └──────────► asistencia.Control
//	       └────────────────────────────────► pagos.Caja
package main

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"time"

	"gymgo/internal/asistencia"
	"gymgo/internal/clases"
	"gymgo/internal/membresias"
	"gymgo/internal/pagos"
	"gymgo/internal/socios"
	"gymgo/internal/validacion"
)

func main() {
	// Fecha fija para que la demostración dé siempre el mismo resultado.
	hoy := time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC)

	// --- Armado del sistema -------------------------------------------------
	registro := socios.NewRegistro()
	gestor := membresias.NewGestor(registro) // Registro cumple membresias.ConsultaSocios
	agenda := clases.NewAgenda(gestor)       // Gestor cumple clases.ValidadorMembresia
	control := asistencia.NewControl(gestor) // Gestor cumple asistencia.ValidadorMembresia
	caja := pagos.NewCaja(registro)          // Registro cumple pagos.BuscadorSocios

	seccion("1. Socios")
	ana := debe(registro.Registrar("Ana Pérez", "1710034065", "ana@correo.com", hoy))
	luis := debe(registro.Registrar("Luis Mora", "0901234567", "luis@correo.com", hoy))
	marta := debe(registro.Registrar("Marta Vera", "1712345675", "marta@correo.com", hoy))
	for _, s := range registro.ListarActivos() {
		fmt.Println(" ", s) // usa el método String() de Socio
	}
	debeSinValor(ana.SetCorreo("ana.perez@correo.com"))
	fmt.Println("  Correo de Ana actualizado a:", ana.Correo())

	seccion("2. Planes y cotización con descuentos (interfaz Descuento)")
	debeSinValor(gestor.CrearPlan("mensual", 30, 30))
	debeSinValor(gestor.CrearPlan("trimestral", 80, 90))
	for _, plan := range gestor.ListarPlanes() {
		fmt.Printf("  Plan %-10s %s por %d días\n", plan.Nombre(), validacion.FormatearMoneda(plan.Precio()), plan.DuracionDias())
	}

	estudiante := debe(membresias.NewDescuentoPromocional("Estudiante", 20))
	politicas := []membresias.Descuento{ // slice de la interfaz: cada elemento es un tipo distinto
		membresias.SinDescuento{},
		membresias.DescuentoPorPermanencia{},
		estudiante,
	}
	mensual := debe(gestor.Plan("mensual"))
	fmt.Println("  Cotización de 6 meses del plan mensual:")
	for _, politica := range politicas {
		total := debe(mensual.Cotizar(6, politica)) // misma llamada, resultado distinto según el tipo
		fmt.Printf("    %-32s %s\n", politica.Nombre(), validacion.FormatearMoneda(total))
	}

	seccion("3. Membresías y pagos (interfaz MetodoPago)")
	tarjeta := debe(pagos.NewTarjeta(3.5))
	transferencia := debe(pagos.NewTransferencia(0.5))
	metodos := []pagos.MetodoPago{pagos.NewEfectivo(), tarjeta, transferencia}
	fmt.Println("  Comisión de cada método sobre $30.00:")
	for _, metodo := range metodos {
		fmt.Printf("    %-14s %s\n", metodo.Nombre(), validacion.FormatearMoneda(metodo.Comision(30)))
	}

	// Ana paga el plan mensual con tarjeta; Luis, con efectivo; Marta, con transferencia.
	cobros := []struct {
		socio  *socios.Socio
		metodo pagos.MetodoPago
	}{{ana, tarjeta}, {luis, pagos.NewEfectivo()}, {marta, transferencia}}
	for _, cobro := range cobros {
		membresia := debe(gestor.Asignar(cobro.socio.ID(), "mensual", hoy))
		pago := debe(caja.Registrar(cobro.socio.ID(), mensual.Precio(), cobro.metodo, hoy))
		fmt.Println(" ", membresia)
		fmt.Println("   ", pago)
	}
	fmt.Println()
	fmt.Println(debe(caja.Comprobante(1)))

	seccion("4. Clases y reservas")
	spinning := debe(agenda.Crear("Spinning", 2, hoy.Add(10*time.Hour)))
	yoga := debe(agenda.Crear("Yoga", 10, hoy.AddDate(0, 0, 1).Add(9*time.Hour)))
	debeSinValor(agenda.Reservar(spinning.ID(), ana.ID()))
	debeSinValor(agenda.Reservar(spinning.ID(), luis.ID()))
	debeSinValor(agenda.Reservar(yoga.ID(), marta.ID()))
	for _, clase := range agenda.Listar() {
		fmt.Println(" ", clase)
	}

	seccion("5. Asistencia")
	debe(control.RegistrarEntrada(ana.ID(), hoy.Add(time.Hour)))
	debe(control.RegistrarEntrada(luis.ID(), hoy.Add(75*time.Minute)))
	fmt.Println("  Socios dentro del gimnasio:", control.Presentes())
	visita := debe(control.RegistrarSalida(ana.ID(), hoy.Add(2*time.Hour+30*time.Minute)))
	fmt.Println(" ", visita)
	fmt.Println("  Socios dentro del gimnasio:", control.Presentes())
	fmt.Println("  Visitas de Ana en diciembre:", control.Contar(ana.ID(), hoy, hoy.AddDate(0, 1, 0)))

	seccion("6. Renovación y vigencia")
	fin := debe(gestor.Membresia(ana.ID())).Fin()
	fmt.Println("  La membresía de Ana vence el", fin.Format("02/01/2006"))
	renovada := debe(gestor.Renovar(ana.ID(), hoy.AddDate(0, 0, 20)))
	fmt.Println("  Después de renovar:", renovada)
	fmt.Println("  Días restantes:", renovada.DiasRestantes(hoy.AddDate(0, 0, 20)))

	seccion("7. Reportes de ingresos")
	hasta := hoy.AddDate(0, 0, 30)
	fmt.Println("  Ingresos del periodo:", validacion.FormatearMoneda(caja.TotalIngresos(hoy, hasta)))
	reparto := caja.IngresosPorMetodo(hoy, hasta)
	nombres := make([]string, 0, len(reparto))
	for nombre := range reparto {
		nombres = append(nombres, nombre)
	}
	sort.Strings(nombres) // los mapas no tienen orden: se ordena para que la salida sea estable
	for _, nombre := range nombres {
		fmt.Printf("    %-14s %s\n", nombre, validacion.FormatearMoneda(reparto[nombre]))
	}

	seccion("8. Manejo de errores (provocados a propósito)")
	mostrarErrores(registro, gestor, agenda, control, caja, spinning, hoy)
}

// mostrarErrores provoca fallos típicos y enseña las tres formas de revisarlos:
// comparar con errors.Is, extraer un tipo con errors.As y leer el mensaje.
func mostrarErrores(
	registro *socios.Registro, gestor *membresias.Gestor, agenda *clases.Agenda,
	control *asistencia.Control, caja *pagos.Caja, spinning *clases.Clase, hoy time.Time,
) {
	// errors.Is: ¿el error (aunque venga envuelto) es este error concreto?
	_, err := registro.Registrar("Ana Duplicada", "1710034065", "otra@correo.com", hoy)
	if errors.Is(err, socios.ErrCedulaDuplicada) {
		fmt.Println("  [cédula repetida]    ", err)
	}

	// errors.As: ¿es un error de validación? Si lo es, se puede leer el campo.
	_, err = registro.Registrar("Pedro Ruiz", "1710034065", "correo-malo", hoy)
	var errCampo *validacion.ErrorCampo
	if errors.As(err, &errCampo) {
		fmt.Printf("  [dato inválido]       campo=%q motivo=%q\n", errCampo.Campo, errCampo.Motivo)
	}

	// Los setters validan: el correo no cambia si el nuevo es inválido.
	socio := debe(registro.Buscar(1))
	if err := socio.SetCorreo("sin-arroba"); err != nil {
		fmt.Printf("  [setter]              %v (el correo sigue siendo %s)\n", err, socio.Correo())
	}

	// Clase llena: Ana y Luis ocuparon los 2 cupos de Spinning.
	if err := agenda.Reservar(spinning.ID(), 3); errors.Is(err, clases.ErrCupoAgotado) {
		fmt.Println("  [clase llena]        ", err)
	}

	// Un socio dado de baja ya no puede entrar ni pagar.
	debeSinValor(registro.DarDeBaja(3))
	if _, err := control.RegistrarEntrada(3, hoy.Add(3*time.Hour)); errors.Is(err, asistencia.ErrAccesoDenegado) {
		fmt.Println("  [acceso denegado]    ", err)
	}
	if _, err := caja.Registrar(3, 30, pagos.NewEfectivo(), hoy); errors.Is(err, socios.ErrSocioInactivo) {
		fmt.Println("  [pago de socio baja] ", err)
	}

	// Plan inexistente y salida sin entrada.
	if _, err := gestor.Asignar(1, "anual", hoy); errors.Is(err, membresias.ErrPlanNoEncontrado) {
		fmt.Println("  [plan inexistente]   ", err)
	}
	// Luis entró y aún no salió: su primera salida es válida y la segunda no.
	debe(control.RegistrarSalida(2, hoy.Add(5*time.Hour)))
	if _, err := control.RegistrarSalida(2, hoy.Add(6*time.Hour)); errors.Is(err, asistencia.ErrSinEntrada) {
		fmt.Println("  [salida repetida]    ", err)
	}
}

// seccion imprime un encabezado para separar las partes de la demostración.
func seccion(titulo string) {
	fmt.Printf("\n=== %s ===\n", titulo)
}

// debe devuelve el valor si no hubo error y detiene el programa si lo hubo.
// Se usa SOLO en esta demostración, donde un error sería un fallo del propio
// ejemplo. En el código de los módulos los errores siempre se devuelven.
func debe[T any](valor T, err error) T {
	if err != nil {
		log.Fatalf("error inesperado en la demostración: %v", err)
	}
	return valor
}

// debeSinValor es la versión de debe para funciones que solo devuelven error.
func debeSinValor(err error) {
	if err != nil {
		log.Fatalf("error inesperado en la demostración: %v", err)
	}
}
