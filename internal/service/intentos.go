package service

import (
	"errors"
	"sync"
	"time"
)

const (
	maxFallas     = 5                // contraseñas mal seguidas antes de bloquear
	tiempoBloqueo = 15 * time.Minute // cuánto dura el bloqueo
)

var ErrDemasiadosIntentos = errors.New("demasiados intentos")

// intentos cuenta las contraseñas mal de cada DNI. Vive en memoria: si la app
// se reinicia, se pierde la cuenta, y para una sola instancia en Render alcanza.
type intentos struct {
	mu     sync.Mutex // varios pedidos de login pueden llegar a la vez
	porDni map[int32]*registroFallas
}

type registroFallas struct {
	fallas int
	desde  time.Time // cuándo fue la primera falla de esta tanda
}

func nuevosIntentos() *intentos {
	return &intentos{porDni: map[int32]*registroFallas{}}
}

// bloqueado dice si el DNI ya agotó sus intentos en los últimos 15 minutos.
func (in *intentos) bloqueado(dni int32) bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	r, ok := in.porDni[dni]
	if !ok {
		return false
	}
	if time.Since(r.desde) > tiempoBloqueo { // ya pasó el tiempo: borrón y cuenta nueva
		delete(in.porDni, dni)
		return false
	}
	return r.fallas >= maxFallas
}

// fallo suma una contraseña mal al DNI.
func (in *intentos) fallo(dni int32) {
	in.mu.Lock()
	defer in.mu.Unlock()
	r, ok := in.porDni[dni]
	if !ok || time.Since(r.desde) > tiempoBloqueo {
		r = &registroFallas{desde: time.Now()}
		in.porDni[dni] = r
	}
	r.fallas++
	in.limpiarViejos()
}

// acerto borra las fallas: entró bien, la cuenta vuelve a cero.
func (in *intentos) acerto(dni int32) {
	in.mu.Lock()
	defer in.mu.Unlock()
	delete(in.porDni, dni)
}

// limpiarViejos evita que el mapa crezca sin fin si alguien prueba miles de DNIs.
// Solo recorre cuando ya hay muchos. Se llama con mu tomado.
func (in *intentos) limpiarViejos() {
	if len(in.porDni) < 1000 {
		return
	}
	for dni, r := range in.porDni {
		if time.Since(r.desde) > tiempoBloqueo {
			delete(in.porDni, dni)
		}
	}
}
