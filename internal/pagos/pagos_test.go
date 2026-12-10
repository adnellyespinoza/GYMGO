package pagos

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"gymgo/internal/socios"
)

var dia = time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

func casi(a, b float64) bool { return math.Abs(a-b) < 0.005 }

func registroDePrueba(t *testing.T) *socios.Registro {
	t.Helper()
	r := socios.NewRegistro()
	if _, err := r.Registrar("Ana Pérez", "1710034065", "ana@correo.com", dia); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Registrar("Luis Mora", "0901234567", "luis@correo.com", dia); err != nil {
		t.Fatal(err)
	}
	if err := r.DarDeBaja(2); err != nil {
		t.Fatal(err)
	}
	return r
}

// TestMetodosDePagoPolimorficos: una sola tabla recorre distintas
// implementaciones de MetodoPago a través de la interfaz.
func TestMetodosDePagoPolimorficos(t *testing.T) {
	tarjeta, err := NewTarjeta(3.5)
	if err != nil {
		t.Fatal(err)
	}
	transferencia, err := NewTransferencia(0.5)
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		metodo   MetodoPago
		nombre   string
		comision float64
	}{
		{NewEfectivo(), "efectivo", 0},
		{tarjeta, "tarjeta", 1.05},
		{transferencia, "transferencia", 0.5},
	}
	for _, c := range casos {
		if c.metodo.Nombre() != c.nombre || !casi(c.metodo.Comision(30), c.comision) {
			t.Errorf("%s: nombre=%q comisión=%v", c.nombre, c.metodo.Nombre(), c.metodo.Comision(30))
		}
	}

	if _, err := NewTarjeta(120); err == nil {
		t.Error("NewTarjeta(120) debía fallar")
	}
	if _, err := NewTransferencia(-1); err == nil {
		t.Error("NewTransferencia(-1) debía fallar")
	}
}

func TestRegistrarPago(t *testing.T) {
	caja := NewCaja(registroDePrueba(t))
	tarjeta, _ := NewTarjeta(3.5)

	pago, err := caja.Registrar(1, 30, tarjeta, dia)
	if err != nil {
		t.Fatal(err)
	}
	if pago.ID() != 1 || pago.Metodo() != "tarjeta" || !casi(pago.Total(), 31.05) {
		t.Errorf("pago incorrecto: %v", pago)
	}

	if _, err := caja.Registrar(99, 30, NewEfectivo(), dia); !errors.Is(err, socios.ErrNoEncontrado) {
		t.Errorf("socio inexistente: llegó %v", err)
	}
	if _, err := caja.Registrar(2, 30, NewEfectivo(), dia); !errors.Is(err, socios.ErrSocioInactivo) {
		t.Errorf("socio de baja: llegó %v", err)
	}
	if _, err := caja.Registrar(1, -5, NewEfectivo(), dia); err == nil {
		t.Error("monto negativo debía fallar")
	}
	if _, err := caja.Registrar(1, 30, nil, dia); !errors.Is(err, ErrMetodoInvalido) {
		t.Errorf("método nil: llegó %v", err)
	}
	// Los intentos fallidos no deben consumir números de pago.
	siguiente, _ := caja.Registrar(1, 10, NewEfectivo(), dia)
	if siguiente.ID() != 2 {
		t.Errorf("el siguiente pago debía ser el 2, fue %d", siguiente.ID())
	}
}

func TestIngresosYReportes(t *testing.T) {
	caja := NewCaja(registroDePrueba(t))
	tarjeta, _ := NewTarjeta(10)

	caja.Registrar(1, 100, NewEfectivo(), dia)                 // 100
	caja.Registrar(1, 50, tarjeta, dia.AddDate(0, 0, 1))       // 55
	caja.Registrar(1, 20, NewEfectivo(), dia.AddDate(0, 1, 0)) // fuera del rango

	desde, hasta := dia, dia.AddDate(0, 0, 7)
	if total := caja.TotalIngresos(desde, hasta); !casi(total, 155) {
		t.Errorf("TotalIngresos = %v, se esperaba 155", total)
	}
	reparto := caja.IngresosPorMetodo(desde, hasta)
	if !casi(reparto["efectivo"], 100) || !casi(reparto["tarjeta"], 55) || len(reparto) != 2 {
		t.Errorf("IngresosPorMetodo = %v", reparto)
	}
	if n := len(caja.PagosDeSocio(1)); n != 3 {
		t.Errorf("PagosDeSocio = %d pagos", n)
	}
}

func TestPagosDeSocioDevuelveCopia(t *testing.T) {
	caja := NewCaja(registroDePrueba(t))
	caja.Registrar(1, 10, NewEfectivo(), dia)
	copia := caja.PagosDeSocio(1)
	copia[0] = nil
	if caja.PagosDeSocio(1)[0] == nil {
		t.Error("PagosDeSocio devolvió el slice interno")
	}
}

func TestComprobante(t *testing.T) {
	caja := NewCaja(registroDePrueba(t))
	caja.Registrar(1, 30, NewEfectivo(), dia)

	texto, err := caja.Comprobante(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, esperado := range []string{"0001", "Ana Pérez", "01/12/2026", "efectivo", "$30.00"} {
		if !strings.Contains(texto, esperado) {
			t.Errorf("el comprobante no contiene %q:\n%s", esperado, texto)
		}
	}
	if _, err := caja.Comprobante(50); !errors.Is(err, ErrPagoNoEncontrado) {
		t.Errorf("comprobante inexistente: llegó %v", err)
	}
}

func TestStringDePago(t *testing.T) {
	caja := NewCaja(registroDePrueba(t))
	pago, _ := caja.Registrar(1, 30, NewEfectivo(), dia)
	if got := pago.String(); !strings.Contains(got, "#1") || !strings.Contains(got, "$30.00") || !strings.Contains(got, "efectivo") {
		t.Errorf("String() = %q", got)
	}
}
