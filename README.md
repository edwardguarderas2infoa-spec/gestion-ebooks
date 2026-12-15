# Sistema de gestión de libros electrónicos

Proyecto integrador desarrollado en **Go** con programación funcional, encapsulación, manejo de errores, interfaces y servicios web.

- **Autor:** Edward Guarderas (trabajo individual) · Ingeniería en Ciberseguridad, Universidad Internacional del Ecuador
- **Fecha:** 14 de diciembre de 2026

## Objetivo
Gestionar un catálogo de libros electrónicos y la biblioteca de cada lector: registro de libros y usuarios, búsqueda, adquisición, progreso de lectura, reseñas y reportes. Las funcionalidades se ofrecen por consola y como servicios web con JSON.

## Cómo ejecutar
```bash
git clone https://github.com/edwardguarderas2infoa-spec/gestion-ebooks.git
cd gestion-ebooks
go run .          # menú de consola
go run . web      # servicios web en http://localhost:8080
go test ./...     # pruebas automatizadas
```
Guía para probar los servicios en PowerShell: [`docs/probar_servicios.md`](docs/probar_servicios.md).

## Estructura
| Carpeta | Contenido |
|---|---|
| `catalogo` | Libros, interfaz `Repositorio` e interfaz `Descuento` |
| `usuarios` | Registro y consulta de lectores |
| `biblioteca` | Libros adquiridos por cada lector |
| `lectura` | Progreso y porcentaje de lectura |
| `resenas` | Calificaciones de 1 a 5 y promedio |
| `busqueda` | Filtros combinables (programación funcional) |
| `reportes` | Totales por género y rankings |
| `errores` | Errores comunes del sistema |
| `api` | Servicios web, JSON, Mutex y pruebas |

## Servicios web (14)
| Método y ruta | Función | Respuesta |
|---|---|---|
| `GET /libros` | Listar libros | 200 |
| `POST /libros` | Registrar un libro | 201 |
| `GET /libros/{id}` | Consultar un libro | 200 |
| `PUT /libros/{id}/precio` | Cambiar el precio | 200 |
| `DELETE /libros/{id}` | Eliminar un libro | 204 |
| `GET /libros/buscar?titulo=&autor=&genero=&max=` | Buscar con filtros combinables | 200 |
| `GET /libros/{id}/promedio` | Calificación promedio | 200 |
| `POST /usuarios` | Registrar un lector | 201 |
| `GET /usuarios/{id}` | Consultar un lector | 200 |
| `GET /usuarios/{id}/biblioteca` | Libros de un lector | 200 |
| `POST /biblioteca` | Adquirir un libro | 201 |
| `POST /resenas` | Reseñar un libro adquirido | 201 |
| `POST /lectura` | Registrar progreso de lectura | 200 |
| `GET /reportes/generos` | Total de libros por género | 200 |

Los errores se devuelven en JSON (`{"error": "..."}`) con el código HTTP correspondiente: 400 dato inválido, 403 operación no permitida, 404 no encontrado, 409 ya existe.

## Decisiones técnicas
- **JSON:** los modelos tienen campos privados (encapsulación), así que `encoding/json` no los ve directamente; `api` los convierte a estructuras con etiquetas `json` y decide qué datos se publican.
- **Concurrencia:** `net/http` atiende cada petición en su propia goroutine. Un `sync.Mutex` en `api.Servidor` protege todo el estado compartido. Con el candado, `go test -race` pasa; sin él, el detector de carreras reporta `DATA RACE`.
- **Seguridad:** límite de 1 MB al cuerpo de las peticiones, rechazo de campos JSON desconocidos, tiempos de espera del servidor (contra clientes lentos), errores internos sin detalles y cabecera `X-Content-Type-Options: nosniff`.
- **Errores:** `errores.ErrValidacion` (personalizado) y errores centinela, reconocidos con `errors.Is` y `errors.As`.
- **Interfaces:** `Repositorio`, `Descuento`, `BuscadorLibros`, `BuscadorUsuarios` y `Verificador` desacoplan los módulos.

## Paquetes
Solo biblioteca estándar de Go: `fmt`, `errors`, `strings`, `strconv`, `sort`, `time`, `bufio`, `os`, `log`, `sync`, `encoding/json`, `net/http`, `testing`, `net/http/httptest`. Sin paquetes de terceros.

## Limitaciones
Los datos se guardan en memoria y se pierden al detener el servidor; no hay autenticación ni pagos; no se lee el contenido de los libros.
