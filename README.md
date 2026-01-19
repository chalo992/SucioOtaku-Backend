# SucioOtaku - Backend

## 📖 Descripción del proyecto
SucioOtaku es el backend de una plataforma relacionada con anime, diseñada para soportar funcionalidades
como gestión de usuarios, altas de animes, juegos de trivia (adivina el anime/personaje por la imagen,
adivina el anime/personaje por pistas, etc) y comunicación entre microservicios. Este backend se encarga 
de manejar la lógica del juego, almacenamiento de datos y autenticación de usuarios.

---

## 🛠 Tecnologías utilizadas

- **Lenguaje y Frameworks**
  - [Go (Golang)](https://golang.org/) - Lenguaje principal.
  - [Fiber](https://gofiber.io/) - Framework web para manejo de rutas, middleware y WebSocket.
  - [GORM](https://gorm.io/) - ORM para manejo de bases de datos.
  - `bcrypt` - Para encriptación de contraseñas.
  - `"net/smtp"` - Para envío de correos electrónicos.
  - `cors` - Manejo de políticas CORS.

- **Base de datos**
  - PostgreSQL / MySQL (usando drivers `gorm.io/driver/postgres` y `gorm.io/driver/mysql`).

- **Otras dependencias**
  - JWT (`github.com/golang-jwt/jwt/v5`) para autenticación.
  - `godotenv` para cargar variables de entorno desde `.env`.

---

## ⚙ Funcionalidades principales

- Registro, login y gestión de usuarios (JWT + bcrypt)
- Creación y edición de animes, personajes y categorías
- Juegos de trivia y minijuegos de anime
- Sistema de puntos y estadísticas de usuarios
- Gestión de sesiones de juego y validación de permisos
- Envío de correos electrónicos (por ejemplo, recuperación de contraseña)
- Almacenamiento y recuperación de imágenes de animes y personajes

---


---

## 🚀 Cómo ejecutar el proyecto

1. Clonar el repositorio:
```bash
git clone https://github.com/chalo992/SucioOtaku-Backend.git
cd SucioOtaku-Backend
