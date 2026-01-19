package controller

import (
	"SO/database"
	"SO/model"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

var (
	Clients    = make(map[*websocket.Conn]bool)
	clientsMux sync.Mutex // 👈 Mutex global para proteger el mapa
	Broadcast  = make(chan model.Message)
)

// Maneja la difusión de mensajes a todos los clientes conectados
func StartMessageHandler() {
	go func() {
		for {
			msg := <-Broadcast

			// Guardar en base de datos
			if err := database.DB.Create(&msg).Error; err != nil {
				log.Println("Error al guardar mensaje:", err)
			}

			// Difundir a todos los clientes (protegido con mutex)
			clientsMux.Lock()
			for client := range Clients {
				if err := client.WriteJSON(msg); err != nil {
					client.Close()
					delete(Clients, client)
				}
			}
			clientsMux.Unlock()
		}
	}()
}

// Manejador WebSocket por cliente
func ChatGlobal(c *websocket.Conn) {
	defer func() {
		clientsMux.Lock()
		delete(Clients, c)
		clientsMux.Unlock()
		c.Close()
	}()

	clientsMux.Lock()
	Clients[c] = true
	clientsMux.Unlock()

	var msg model.Message
	for {
		if err := c.ReadJSON(&msg); err != nil {
			logMsg := err.Error()
			if !strings.Contains(logMsg, "websocket: close 1001") {
				log.Println("WebSocket error:", logMsg)
			}
			break
		}
		Broadcast <- msg
	}
}

// Devuelve los últimos 30 mensajes del chat
func UltimosMensajes(c *fiber.Ctx) error {
	var mensajes []model.Message

	err := database.DB.
		Order("created_at desc").
		Limit(30).
		Find(&mensajes).Error

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener mensajes",
		})
	}

	// Invertir para mostrar del más antiguo al más reciente
	for i, j := 0, len(mensajes)-1; i < j; i, j = i+1, j-1 {
		mensajes[i], mensajes[j] = mensajes[j], mensajes[i]
	}

	return c.JSON(mensajes)
}

// Lanza un ticker que cada cierto intervalo borra mensajes antiguos
func StartCleanupRoutine() {
	ticker := time.NewTicker(1 * time.Hour) // cada 1 hora
	go func() {
		for range ticker.C {
			BorrarMensajesAntiguos(30) // borrar mensajes de más de 30 días
		}
	}()
}

// Borra mensajes con más de `dias` días de antigüedad
func BorrarMensajesAntiguos(dias int) {
	fechaLimite := time.Now().AddDate(0, 0, -dias)

	result := database.DB.
		Where("created_at < ?", fechaLimite).
		Delete(&model.Message{})

	if result.Error != nil {
		log.Println("Error al borrar mensajes antiguos:", result.Error)
	} else {
		log.Printf("Se borraron %d mensajes antiguos\n", result.RowsAffected)
	}
}
