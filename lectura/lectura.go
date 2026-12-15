// Package lectura controla el avance de lectura de un libro.
package lectura

import "github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"

// Progreso tiene campos privados para que la página nunca quede fuera de rango.
type Progreso struct {
	idUsuario    int
	idLibro      int
	paginaActual int
	totalPaginas int
}

func NuevoProgreso(idUsuario, idLibro, totalPaginas int) (*Progreso, error) {
	if totalPaginas <= 0 {
		return nil, errores.Validacion("total de páginas", "debe ser mayor que cero")
	}
	return &Progreso{idUsuario: idUsuario, idLibro: idLibro, totalPaginas: totalPaginas}, nil
}

func (p *Progreso) PaginaActual() int { return p.paginaActual }
func (p *Progreso) TotalPaginas() int { return p.totalPaginas }

// Actualizar usa receptor por apuntador (*Progreso) para modificar el original.
func (p *Progreso) Actualizar(pagina int) error {
	if pagina < 0 || pagina > p.totalPaginas {
		return errores.Validacion("página", "está fuera del rango del libro")
	}
	p.paginaActual = pagina
	return nil
}

// Porcentaje convierte los enteros a float64 antes de dividir; si no, la
// división entera daría 0 para cualquier avance menor al 100 %.
func (p *Progreso) Porcentaje() float64 {
	return float64(p.paginaActual) / float64(p.totalPaginas) * 100
}

func (p *Progreso) Terminado() bool {
	return p.paginaActual == p.totalPaginas
}

// clave identifica el progreso de un usuario en un libro.
type clave struct {
	usuario int
	libro   int
}

// Seguimiento guarda el progreso de todos los lectores (un mapa por usuario+libro).
type Seguimiento struct {
	progresos map[clave]*Progreso
}

func NuevoSeguimiento() *Seguimiento {
	return &Seguimiento{progresos: make(map[clave]*Progreso)}
}

// Actualizar crea el progreso la primera vez y lo modifica las siguientes.
// En la primera vez se valida la página ANTES de guardar, para no dejar
// registros a medias si el dato es inválido.
func (s *Seguimiento) Actualizar(idUsuario, idLibro, totalPaginas, pagina int) (*Progreso, error) {
	k := clave{idUsuario, idLibro}
	p, existe := s.progresos[k]
	if !existe {
		nuevo, err := NuevoProgreso(idUsuario, idLibro, totalPaginas)
		if err != nil {
			return nil, err
		}
		if err := nuevo.Actualizar(pagina); err != nil {
			return nil, err
		}
		s.progresos[k] = nuevo
		return nuevo, nil
	}
	if err := p.Actualizar(pagina); err != nil {
		return nil, err
	}
	return p, nil
}
