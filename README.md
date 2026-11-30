## Objetivo
Gestionar un catálogo de libros electrónicos y la biblioteca personal de cada lector: registro, búsqueda, adquisición, progreso de lectura y reseñas.

## Módulos
| Módulo | Descripción |
|---|---|
| catalogo | Alta, edición, baja y consulta de libros |
| usuarios | Registro y consulta de lectores |
| biblioteca | Adquisición de libros y biblioteca personal |
| lectura | Página actual y porcentaje de avance |
| resenas | Calificaciones de 1 a 5 y comentarios |
| busqueda | Búsqueda por título, autor, género y precio |
| reportes | Más leídos, mejor calificados y total por género |

## Alcance
- **Incluye:** gestión en memoria con estructuras de Go, validación de datos y lógica funcional.
- **No incluye:** pagos reales, lectura del contenido del libro, base de datos externa ni interfaz gráfica.

## Programación funcional
- Funciones puras para los cálculos (promedios, porcentajes, totales).
- Funciones de orden superior (`filtrar`) y closures (`porGenero`).
- Efectos secundarios aislados en pocas funciones.

## Paquetes utilizados
Solo biblioteca estándar de Go: `fmt`, `strings`, `sort`, `errors`, `time`, `os`.
Etapas siguientes: `encoding/json`, `net/http`, `sync`, `testing`, `net/http/httptest`.

Paquetes de terceros: ninguno.

## Estructura del repositorio
```
gestion-ebooks/
  main.go
  go.mod
  README.md
  catalogo/
  usuarios/
  biblioteca/
  lectura/
  resenas/
  busqueda/
  reportes/
  docs/        (PDF de la Etapa 1)
```

## Cómo ejecutar
```bash
git clone https://github.com/edwardguarderas2infoa-spec/gestion-ebooks.git
cd gestion-ebooks
go run .
```

## Autor
EDWARD GUARDERAS - Estudiante de Ciberseguridad
