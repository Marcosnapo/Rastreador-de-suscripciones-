# Proyecto: Laboratorio Full-Stack (Go + React vs. Svelte)

Este proyecto es un Rastreador de Suscripciones full-stack construido no solo como una aplicación funcional, sino como un laboratorio de pruebas para comparar arquitecturas y medir el rendimiento del mundo real.

El backend es una API RESTful segura construida en Go, y se conecta a dos aplicaciones frontend funcionalmente idénticas: una en React y otra en Svelte.

---

## ## Stack Tecnológico 🛠️
* **Backend**: Go (Golang) con Gin (API) y JWT (Autenticación).
* **Frontend (Experimento)**: React.js (con Vite) **y** SvelteKit.
* **Estilos**: Tailwind CSS (vía CDN).
* **Base de Datos**: PostgreSQL.
* **Infraestructura**: Docker, Docker Compose y Nginx (para el build de producción).

---
Artículos de Análisis y Hallazgos 📊
El verdadero objetivo de este proyecto fue cuantificar el rendimiento. Los hallazgos de todas nuestras pruebas están documentados en esta serie de artículos:

https://marcosnapo.wordpress.com/proyecto-subtracker-un-laboratorio-full-stack-de-alto-rendimiento-go-react-svelte/

---

## ## Cómo Ejecutar este Laboratorio

Todos los servicios están containerizados. Para levantar el entorno de desarrollo completo (Backend, DB, React Dev y Svelte Dev):

```bash
# Asegúrate de que los puertos 5175, 5174, 8080 y 5432 estén libres.
docker-compose up --build

Backend API: http://localhost:8080

Frontend (React): http://localhost:5175

Frontend (Svelte): http://localhost:5174

