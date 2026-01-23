# 🧼 SucioOtaku – Backend

Backend de **SucioOtaku**, una plataforma de juegos y trivia basada en anime.
Soporta gestión de usuarios, animes, personajes, juegos interactivos y sistema
de puntos con un rank.

---

## 🌐 Plataforma online

👉 https://suciootaku.com  


---

## 🖼 Capturas de pantalla

### 👤 dashboard de Usuario
![Perfil](./docs/screenshots/dashboard.png)

### 🎮 Juego de Adivina el Anime
![Trivia](./docs/screenshots/adivinaElAnime.png)

### 🎮 Juego de Adivina por Pistas
![Ranking](./docs/screenshots/adivinaPorPistas.png)

---

## 📖 Descripción del proyecto

SucioOtaku es el backend de una plataforma relacionada con anime, diseñada para
soportar funcionalidades como:

- Gestión de usuarios
- Altas de animes, personajes y categorías
- Juegos de trivia (adivinar anime/personaje por imagen o pistas)
- Sistema de puntos y estadísticas
- Autenticación y autorización segura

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
- PostgreSQL (principal)
- MySQL (compatible vía GORM)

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
├── controller/     # Controladores HTTP, lógica de negocio y comunicación con BD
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


