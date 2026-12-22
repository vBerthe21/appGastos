package web

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/vBerthe21/appGastos/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListarTransaccionesGrupo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.ParseInt(id, 10, 32)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	filas, err := h.svc.ListarPorGrupo(r.Context(), int32(idInt))
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al listar transacciones", http.StatusInternalServerError)
		return
	}

	for _, t := range filas {
		fmt.Fprintf(w, "%d | %s | %s %s | %s | %.2f | %s\n",
			t.ID,
			t.Fecha.Format("02/01/2006"),
			t.Nombre,
			t.Apellido,
			t.Tipo,
			t.Monto,
			t.Descripcion)
	}
}

func (h *Handler) ListarTransaccionesUsuario(w http.ResponseWriter, r *http.Request) {
	dni := r.PathValue("dni")
	dniInt, err := strconv.ParseInt(dni, 10, 32)
	if err != nil {
		http.Error(w, "DNI inválido", http.StatusBadRequest)
		return
	}
	filas, err := h.svc.ListarPorUsuario(r.Context(), int32(dniInt))
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al listar transacciones", http.StatusInternalServerError)
		return
	}

	for _, t := range filas {
		fmt.Fprintf(w, "%d | %s | %s %s | %s | %.2f | %s | %s\n",
			t.ID,
			t.Fecha.Format("02/01/2006"),
			t.Nombre,
			t.Apellido,
			t.Tipo,
			t.Monto,
			t.Descripcion,
			t.Grupo)
	}
}
