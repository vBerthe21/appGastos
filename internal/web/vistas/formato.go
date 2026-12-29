package vistas

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// pesos formatea un monto al estilo argentino: 89000 -> "$ 89.000", 1500.5 -> "$ 1.500,50".
func pesos(v float64) string {
	signo := ""
	if v < 0 {
		signo = "− " // el número negativo se formatea como positivo y el signo va adelante del $
		v = -v
	}
	entero := int64(v)
	centavos := int64(math.Round((v - float64(entero)) * 100))
	if centavos == 100 {
		entero++
		centavos = 0
	}

	s := strconv.FormatInt(entero, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}

	res := signo + "$ " + b.String()
	if centavos != 0 {
		res += fmt.Sprintf(",%02d", centavos)
	}
	return res
}

// signo devuelve el signo que va adelante del monto según el tipo de transacción.
func signo(tipo string) string {
	if tipo == "I" {
		return "+ "
	}
	return "− "
}

// claseEstado elige el color de la etiqueta según el estado que devuelve la vista.
func claseEstado(estado string) string {
	switch estado {
	case "Piso superado", "Tope superado":
		return "etiqueta-peligro"
	case "Cerca del piso", "Cerca del tope":
		return "etiqueta-aviso"
	case "OK", "Sin gastos":
		return "etiqueta-ok"
	default:
		return "etiqueta-neutra"
	}
}

// iniciales devuelve la primera letra del nombre y del apellido: "Juan", "Perez" -> "JP".
func iniciales(nombre, apellido string) string {
	res := ""
	for _, palabra := range []string{nombre, apellido} {
		for _, letra := range palabra { // range sobre un string recorre letras, no bytes (sirve para Á, Ñ...)
			res += strings.ToUpper(string(letra))
			break // solo la primera
		}
	}
	return res
}

// Pesos y Signo son las mismas funciones, exportadas para usarlas fuera de vistas (el bot).
func Pesos(v float64) string   { return pesos(v) }
func Signo(tipo string) string { return signo(tipo) }
