package sessions

import "sync"

var (
	mu              sync.Mutex
	SesionesActivas = make(map[uint]string) // userID -> token de sesión
)

func CrearSesion(userID uint, token string) {
	mu.Lock()
	defer mu.Unlock()
	SesionesActivas[userID] = token
}

func ValidarSesion(userID uint, token string) bool {
	mu.Lock()
	defer mu.Unlock()
	sesion, ok := SesionesActivas[userID]
	return ok && sesion == token
}

func EliminarSesion(userID uint) {
	mu.Lock()
	defer mu.Unlock()
	delete(SesionesActivas, userID)
}
