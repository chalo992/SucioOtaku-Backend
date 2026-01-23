# 🧼 SucioOtaku – Backend

![License](https://img.shields.io/badge/license-MIT-green)

Backend de **SucioOtaku**, una plataforma de juegos y trivia basada en anime.
Soporta gestión de usuarios, animes, personajes, juegos interactivos y sistema
de puntos con ranking global.

---

## 🌐 Plataforma online

👉 https://suciootaku.com  


---

## 🖼 Capturas de pantalla

### 👤 Dashboard de Usuario
![Dashboard](./docs/screenshots/dashboard.png)

### 🎮 Juego de Adivina el Anime
![AdivinaElAnime](./docs/screenshots/adivinaElAnime.png)

### 🎮 Juego de Adivina por Pistas
![AdivinaPorPistas](./docs/screenshots/adivinaPorPistas.png)

### 🎮 Juego de Pasapalabras
![Pasapalabras](./docs/screenshots/pasapalabras.png)

---

## 📖 Descripción del proyecto

SucioOtaku es el backend de una plataforma relacionada con anime, diseñada para
soportar funcionalidades como:

- Gestión de usuarios y roles 
- Altas de animes, personajes y categorías
- Juegos de trivia (adivinar anime/personaje por imagen o pistas)
- Sistema de puntos y estadísticas
- Autenticación y autorización segura
- Chat global para usuarios

El backend se encarga de la **lógica del juego**, **persistencia de datos**,
**validaciones**, **seguridad** y **comunicación con el frontend**.

---

## 🛠 Tecnologías utilizadas

### Lenguaje y Frameworks
- **Go (Golang)** – Lenguaje principal
- **Fiber** – Framework web (HTTP, middleware, WebSocket)
- **GORM** – ORM para base de datos
- **JWT** – Autenticación basada en tokens
- **bcrypt** – Hash de contraseñas
- **net/smtp** – Envío de correos
- **godotenv** – Manejo de variables de entorno
- **CORS middleware**

### Base de datos
- PostgreSQL 


---

## ⚙ Funcionalidades principales

- Registro y login de usuarios
- Autenticación JWT
- Roles y permisos
- CRUD de animes, personajes y categorías
- Juegos de trivia y minijuegos
- Sistema de puntos y rankings
- Estadísticas por usuario
- Envío de emails (recuperación de contraseña, notificaciones)
- Gestión de imágenes de animes y personajes

---

## 🧩 Arquitectura del proyecto

```text
├── config/         # Configuración general
├── controller/     # Controladores HTTP
├── database/       # Conexión con la base de datos y migración de esquemas
├── imagenes/       # Imágenes de animes y personajes 
├── middleware/     # JWT, autenticación, seguridad
├── models/         # Modelos de dominio (GORM)
├── router/         # Definición de rutas
├── docs/           # Documentación y screenshots
│   └── screenshots/
├── main.go
├── go.mod
└── go.sum
```

---

> Este proyecto fue desarrollado y probado con Go 1.23.

---

## 🚀 Instalación y ejecución local

### Requisitos
- Go 1.23+
- PostgreSQL
- Git

### Pasos

```bash
git clone https://github.com/tu-usuario/sucioOtaku-backend.git
cd sucioOtaku-backend
cp .env.example .env
go mod tidy
go run main.go
```

---

## 🔐 Variables de entorno

Ejemplo de `.env`:

```env
DB_HOST=localhost
DB_USER=TuUserDB
DB_PASS=TuPasswordDB
DB_NAME=TuDBName
DB_PORT=5432

SERVER_HOST=:8080

JWT_SECRET=secret

EMAIL_HOST=example@gmail.com
EMAIL_PORT=587
EMAIL_USERNAME=TuEmailName
EMAIL_PASSWORD=TuEmailPassword

BASE_URL=http://localhost:8080
ORIGIN_URL=origin_url
```

---

## 📄 Licencia

Este proyecto está bajo la licencia [MIT](LICENSE).
