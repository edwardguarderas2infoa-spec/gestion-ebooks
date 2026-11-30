package biblioteca

import (
	"errors"
	"time"
)

type Adquisicion struct {
	IDUsuario int
	IDLibro   int
	Fecha     time.Time
}

var adquisiciones []Adquisicion

func TieneLibro(idUsuario, idLibro int) bool {
	for _, a := range adquisiciones {
		if a.IDUsuario == idUsuario && a.IDLibro == idLibro {
			return true
		}
	}
	return false
}

func Adquirir(idUsuario, idLibro int) error {
	if TieneLibro(idUsuario, idLibro) {
		return errors.New("el usuario ya tiene este libro")
	}
	adquisiciones = append(adquisiciones, Adquisicion{idUsuario, idLibro, time.Now()})
	return nil
}

func LibrosDeUsuario(idUsuario int) []int {
	var ids []int
	for _, a := range adquisiciones {
		if a.IDUsuario != idUsuario {
			continue
		}
		ids = append(ids, a.IDLibro)
	}
	return ids
}
