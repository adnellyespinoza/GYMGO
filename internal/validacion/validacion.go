// Package validacion reúne las reglas de validación y formato que comparten
// todos los módulos. Las funciones no guardan estado: reciben un valor y
// devuelven nil si es correcto o un *ErrorCampo que explica qué falló.
package validacion

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// ErrorCampo es el error que devuelven las validaciones. Indica qué campo
// falló y por qué. Quien lo recibe puede distinguirlo de otros errores con
// errors.As y leer Campo y Motivo (por ejemplo, para marcar un campo de un
// formulario web en la Etapa 3).
type ErrorCampo struct {
	Campo  string
	Motivo string
}

// Error implementa la interfaz error.
func (e *ErrorCampo) Error() string {
	return fmt.Sprintf("%s inválido: %s", e.Campo, e.Motivo)
}

// errCampo construye un *ErrorCampo ya convertido a error.
func errCampo(campo, motivo string) error {
	return &ErrorCampo{Campo: campo, Motivo: motivo}
}

var expresionCorreo = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// ValidarCorreo comprueba que el texto tenga formato de correo electrónico.
func ValidarCorreo(correo string) error {
	if !expresionCorreo.MatchString(strings.TrimSpace(correo)) {
		return errCampo("correo", "no tiene un formato válido (ejemplo: nombre@dominio.com)")
	}
	return nil
}

// ValidarNombre exige un nombre con al menos 3 caracteres útiles.
func ValidarNombre(nombre string) error {
	if utf8.RuneCountInString(strings.TrimSpace(nombre)) < 3 {
		return errCampo("nombre", "debe tener al menos 3 caracteres")
	}
	return nil
}

// ValidarTexto exige que un texto no esté vacío. Sirve para nombres de planes,
// de clases y de métodos de pago, donde el campo cambia pero la regla es la misma.
func ValidarTexto(campo, valor string) error {
	if strings.TrimSpace(valor) == "" {
		return errCampo(campo, "no puede estar vacío")
	}
	return nil
}

// ValidarPositivo exige un número decimal mayor que cero (precios, montos).
func ValidarPositivo(campo string, valor float64) error {
	if valor <= 0 {
		return errCampo(campo, "debe ser mayor que cero")
	}
	return nil
}

// ValidarEnteroPositivo exige un entero mayor que cero (cupos, días, ids).
func ValidarEnteroPositivo(campo string, valor int) error {
	if valor <= 0 {
		return errCampo(campo, "debe ser mayor que cero")
	}
	return nil
}

// Límites del negocio. Existen para que ningún dato absurdo (por ejemplo un
// precio de 1e300 o un cupo de 9 trillones) entre al sistema: con valores así
// los cálculos desbordan, los totales se vuelven infinitos y el JSON no puede
// representarlos. Están aquí, en un solo lugar, para que todos los módulos
// apliquen los mismos topes.
const (
	PrecioMaximo              = 100000.0 // precio máximo de un plan, en dólares
	MontoMaximoPago           = 100000.0 // monto máximo de un pago, en dólares
	DuracionMaximaDias        = 3650     // duración máxima de un plan (10 años)
	CupoMaximoClase           = 500      // cupo máximo de una clase
	PeriodosMaximosCotizacion = 120      // periodos máximos al cotizar (10 años de planes mensuales)
)

// ValidarEnteroEnRango exige un entero entre minimo y maximo, ambos incluidos.
func ValidarEnteroEnRango(campo string, valor, minimo, maximo int) error {
	if valor < minimo || valor > maximo {
		return errCampo(campo, fmt.Sprintf("debe estar entre %d y %d", minimo, maximo))
	}
	return nil
}

// ValidarDecimalEnRango exige un decimal entre minimo y maximo, ambos
// incluidos. Los valores NaN e infinito no cumplen ninguna comparación, por
// lo que también se rechazan.
func ValidarDecimalEnRango(campo string, valor, minimo, maximo float64) error {
	if !(valor >= minimo && valor <= maximo) {
		return errCampo(campo, fmt.Sprintf("debe estar entre %g y %g", minimo, maximo))
	}
	return nil
}

// ValidarCedula verifica una cédula ecuatoriana de 10 dígitos con el
// algoritmo del módulo 10 (coeficientes 2,1,2,1,2,1,2,1,2).
func ValidarCedula(cedula string) error {
	if len(cedula) != 10 {
		return errCampo("cédula", "debe tener 10 dígitos")
	}

	digitos := make([]int, 10)
	for i, r := range cedula {
		if r < '0' || r > '9' {
			return errCampo("cédula", "solo puede contener números")
		}
		digitos[i] = int(r - '0')
	}

	provincia := digitos[0]*10 + digitos[1]
	if (provincia < 1 || provincia > 24) && provincia != 30 {
		return errCampo("cédula", "el código de provincia no es válido")
	}
	if digitos[2] > 5 {
		return errCampo("cédula", "el tercer dígito no es válido")
	}

	// Algoritmo módulo 10: los dígitos en posición par (0, 2, 4…) se duplican
	// y, si pasan de 9, se les resta 9. El décimo dígito es el verificador.
	suma := 0
	for i := 0; i < 9; i++ {
		valor := digitos[i]
		if i%2 == 0 {
			valor *= 2
			if valor > 9 {
				valor -= 9
			}
		}
		suma += valor
	}

	verificador := (10 - suma%10) % 10
	if verificador != digitos[9] {
		return errCampo("cédula", "el dígito verificador no coincide")
	}
	return nil
}

// FormatearMoneda devuelve un valor en dólares con dos decimales, p. ej. "$25.50".
func FormatearMoneda(valor float64) string {
	return fmt.Sprintf("$%.2f", valor)
}
