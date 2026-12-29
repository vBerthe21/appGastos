package web

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/vBerthe21/appGastos/internal/service"
	"github.com/vBerthe21/appGastos/internal/web/vistas"
)

// Bot atiende los mensajes que Telegram nos reenvía (webhook).
type Bot struct {
	svc     *service.Service
	secreto string
}

func NewBot(svc *service.Service, secreto string) *Bot {
	return &Bot{svc: svc, secreto: secreto}
}

// update es la parte del JSON de Telegram que nos interesa.
// Ejemplo de lo que llega: {"message":{"chat":{"id":987654321},"text":"gasto 1500 super"}}
type update struct {
	Message *struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

const ayudaBot = `Comandos:
gasto 1.500 super → anota un gasto personal de hoy
ingreso 50.000 sueldo → anota un ingreso
saldo → tu dinero, piso y tope
ultimos → tus últimos 5 movimientos

Los centavos van con coma: gasto 1.500,50 kiosco`

func (b *Bot) Webhook(w http.ResponseWriter, r *http.Request) {
	// Solo Telegram conoce el secreto: lo manda en este encabezado en cada pedido.
	recibido := r.Header.Get("X-Telegram-Bot-Api-Secret-Token")
	if b.secreto == "" || subtle.ConstantTimeCompare([]byte(recibido), []byte(b.secreto)) != 1 {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	var u update
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil || u.Message == nil {
		return // algo que no es un mensaje de texto (una edición, un sticker...): 200 y lo ignoramos
	}

	chat := u.Message.Chat.ID
	texto := b.responder(r.Context(), chat, u.Message.Text)

	// Respondemos en la misma respuesta del webhook: Telegram lee este JSON y manda el mensaje.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"method":  "sendMessage",
		"chat_id": chat,
		"text":    texto,
	})
}

func (b *Bot) responder(ctx context.Context, chat int64, texto string) string {
	campos := strings.Fields(texto)
	if len(campos) == 0 {
		return ayudaBot
	}
	comando := strings.ToLower(strings.TrimPrefix(campos[0], "/"))

	// Vincular es lo único que se puede hacer sin estar vinculado.
	if comando == "start" || comando == "vincular" {
		if len(campos) < 2 {
			return "Hola. Para usar el bot, vinculá tu cuenta: en la app, Ajustes → Bot de Telegram → Vincular."
		}
		err := b.svc.VincularTelegram(ctx, chat, campos[1])
		if errors.Is(err, service.ErrValidacion) {
			return mensajeValidacion(err)
		}
		if err != nil {
			log.Println(err)
			return "Algo falló, probá de nuevo."
		}
		return "Listo, vinculaste tu cuenta.\n\n" + ayudaBot
	}

	dni, err := b.svc.DniDeChat(ctx, chat)
	if errors.Is(err, service.ErrNoExiste) {
		return "Primero vinculá tu cuenta: en la app, Ajustes → Bot de Telegram → Vincular."
	}
	if err != nil {
		log.Println(err)
		return "Algo falló, probá de nuevo."
	}

	switch comando {
	case "gasto":
		return b.cargar(ctx, dni, "G", campos[1:])
	case "ingreso":
		return b.cargar(ctx, dni, "I", campos[1:])
	case "saldo":
		return b.saldo(ctx, dni)
	case "ultimos", "últimos":
		return b.ultimos(ctx, dni)
	default:
		return ayudaBot
	}
}

// montoArgentino pasa "1.500,50" a "1500.50", que es lo que entiende validarYConvertir.
func montoArgentino(s string) string {
	s = strings.ReplaceAll(s, ".", "")
	return strings.ReplaceAll(s, ",", ".")
}

func (b *Bot) cargar(ctx context.Context, dni int32, tipo string, args []string) string {
	if len(args) == 0 {
		return "Falta el monto. Ejemplo: gasto 1.500 super"
	}
	n := service.NuevaTransaccion{
		DniUsuario:  dni,
		Fecha:       time.Now().In(zonaAR),
		Tipo:        tipo,
		Monto:       montoArgentino(args[0]),
		Descripcion: strings.Join(args[1:], " "),
	}
	_, err := b.svc.CrearTransaccion(ctx, n)
	if errors.Is(err, service.ErrValidacion) {
		return mensajeValidacion(err)
	}
	if err != nil {
		log.Println(err)
		return "No se pudo guardar, probá de nuevo."
	}

	e, err := b.svc.EstadoUsuario(ctx, dni)
	if err != nil {
		log.Println(err)
		return "Anotado."
	}
	return fmt.Sprintf("Anotado. Ahora tenés %s.%s", vistas.Pesos(e.Dinero), avisos(e))
}

// avisos agrega una línea por cada alerta de piso o tope.
func avisos(e service.Estado) string {
	var lineas []string
	switch e.EstadoPiso {
	case "Piso superado", "Cerca del piso":
		lineas = append(lineas, "⚠️ "+e.EstadoPiso)
	}
	switch e.EstadoTope {
	case "Tope superado", "Cerca del tope":
		lineas = append(lineas, "⚠️ "+e.EstadoTope)
	}
	if len(lineas) == 0 {
		return ""
	}
	return "\n" + strings.Join(lineas, "\n")
}

func (b *Bot) saldo(ctx context.Context, dni int32) string {
	e, err := b.svc.EstadoUsuario(ctx, dni)
	if err != nil {
		log.Println(err)
		return "Algo falló, probá de nuevo."
	}
	texto := fmt.Sprintf("Tenés %s.\nPiso: %s", vistas.Pesos(e.Dinero), e.EstadoPiso)
	texto += "\nTope: " + e.EstadoTope
	if e.MontoTope != nil {
		texto += fmt.Sprintf(" (gastaste %s de %s)", vistas.Pesos(e.Gastado), vistas.Pesos(*e.MontoTope))
	}
	return texto
}

func (b *Bot) ultimos(ctx context.Context, dni int32) string {
	movs, err := b.svc.ListarPorUsuario(ctx, dni)
	if err != nil {
		log.Println(err)
		return "Algo falló, probá de nuevo."
	}
	if len(movs) == 0 {
		return "Todavía no cargaste nada."
	}
	if len(movs) > 5 {
		movs = movs[:5]
	}
	var lineas []string
	for _, t := range movs {
		lineas = append(lineas, fmt.Sprintf("%s  %s%s  %s (%s)",
			t.Fecha.Format("02/01"), vistas.Signo(t.Tipo), vistas.Pesos(t.Monto), t.Descripcion, t.Grupo))
	}
	return strings.Join(lineas, "\n")
}
