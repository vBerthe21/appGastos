package vistas

import (
	"fmt"

	"github.com/vBerthe21/appGastos/internal/service"
)

// Mes junta los movimientos de un mismo mes, con sus totales.
type Mes struct {
	Titulo   string // ej: "Diciembre 2026"
	Ingresos float64
	Gastos   float64
	Movs     []service.Transaccion
}

var nombresMes = []string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
	"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"}

// agruparPorMes recibe los movimientos ya ordenados del más nuevo al más viejo
// y los corta en un grupo cada vez que cambia el mes.
func agruparPorMes(movs []service.Transaccion) []Mes {
	var meses []Mes
	for _, t := range movs {
		titulo := fmt.Sprintf("%s %d", nombresMes[t.Fecha.Month()-1], t.Fecha.Year())
		// Si es el primero, o cambió el mes respecto del anterior, abrimos un mes nuevo
		if len(meses) == 0 || meses[len(meses)-1].Titulo != titulo {
			meses = append(meses, Mes{Titulo: titulo})
		}
		actual := &meses[len(meses)-1]
		actual.Movs = append(actual.Movs, t)
		if t.Tipo == "I" {
			actual.Ingresos += t.Monto
		} else {
			actual.Gastos += t.Monto
		}
	}
	return meses
}
