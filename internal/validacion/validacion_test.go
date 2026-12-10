package validacion

import (
	"errors"
	"math"
	"testing"
)

func TestValidarCedula(t *testing.T) {
	casos := []struct {
		cedula string
		valida bool
	}{
		{"1710034065", true},
		{"0901234567", true},
		{"1712345675", true},
		{"1710034066", false}, // dígito verificador incorrecto
		{"9910034065", false}, // provincia inexistente
		{"1760034065", false}, // tercer dígito inválido
		{"17100340", false},   // longitud incorrecta
		{"17100A4065", false}, // carácter no numérico
	}
	for _, c := range casos {
		err := ValidarCedula(c.cedula)
		if (err == nil) != c.valida {
			t.Errorf("ValidarCedula(%q): válida=%v, error=%v", c.cedula, c.valida, err)
		}
	}
}

func TestValidarCorreo(t *testing.T) {
	if err := ValidarCorreo("ana@correo.com"); err != nil {
		t.Errorf("se esperaba correo válido: %v", err)
	}
	for _, malo := range []string{"ana@correo", "ana.correo.com", "@correo.com", ""} {
		if err := ValidarCorreo(malo); err == nil {
			t.Errorf("ValidarCorreo(%q) debía fallar", malo)
		}
	}
}

func TestValidarNombreYTextos(t *testing.T) {
	if err := ValidarNombre("Ñu"); err == nil {
		t.Error("dos caracteres debían fallar")
	}
	if err := ValidarNombre("Ñuñoa"); err != nil {
		t.Errorf("los acentos y la ñ cuentan como un carácter: %v", err)
	}
	if err := ValidarTexto("campo", "   "); err == nil {
		t.Error("texto en blanco debía fallar")
	}
	if err := ValidarPositivo("monto", 0); err == nil {
		t.Error("cero debía fallar")
	}
	if err := ValidarEnteroPositivo("cupo", -1); err == nil {
		t.Error("negativo debía fallar")
	}
}

// TestErrorCampoSeRecuperaConErrorsAs comprueba que el error tipado se puede
// distinguir de otros errores y que expone el campo que falló.
func TestErrorCampoSeRecuperaConErrorsAs(t *testing.T) {
	err := ValidarCorreo("malo")
	var errCampo *ErrorCampo
	if !errors.As(err, &errCampo) {
		t.Fatalf("se esperaba *ErrorCampo, llegó %T", err)
	}
	if errCampo.Campo != "correo" || errCampo.Motivo == "" {
		t.Errorf("ErrorCampo incompleto: %+v", errCampo)
	}
}

func TestFormatearMoneda(t *testing.T) {
	if got := FormatearMoneda(25.5); got != "$25.50" {
		t.Errorf("FormatearMoneda(25.5) = %q", got)
	}
}

func TestValidarRangos(t *testing.T) {
	if err := ValidarEnteroEnRango("cupo", 500, 1, CupoMaximoClase); err != nil {
		t.Errorf("el tope exacto debe ser válido: %v", err)
	}
	for _, malo := range []int{0, 501, -1, int(^uint(0) >> 1)} {
		if err := ValidarEnteroEnRango("cupo", malo, 1, CupoMaximoClase); err == nil {
			t.Errorf("ValidarEnteroEnRango(%d) debía fallar", malo)
		}
	}
	if err := ValidarDecimalEnRango("monto", 0.01, 0.01, MontoMaximoPago); err != nil {
		t.Errorf("el mínimo exacto debe ser válido: %v", err)
	}
	// NaN e infinito no cumplen ninguna comparación: deben rechazarse.
	for _, malo := range []float64{0, -1, MontoMaximoPago + 0.01, 1.7e308, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if err := ValidarDecimalEnRango("monto", malo, 0.01, MontoMaximoPago); err == nil {
			t.Errorf("ValidarDecimalEnRango(%v) debía fallar", malo)
		}
	}
}
