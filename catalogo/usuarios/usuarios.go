package usuarios

import (
	"errors"
	"strings"
	"time"
)

type Usuario struct {
	ID       int
	Nombre   string
	Correo   string
	Registro time.Time
}

var usuarios []Usuario
var siguienteID = 1

func Registrar(nombre, correo string) (Usuario, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return Usuario{}, errors.New("el nombre es obligatorio")
	}
	if !strings.Contains(correo, "@") {
		return Usuario{}, errors.New("el correo no es valido")
	}
	for _, u := range usuarios {
		if u.Correo == correo {
			return Usuario{}, errors.New("el correo ya esta registrado")
		}
	}
	u := Usuario{siguienteID, nombre, correo, time.Now()}
	siguienteID++
	usuarios = append(usuarios, u)
	return u, nil
}

func Listar() []Usuario {
	copia := make([]Usuario, len(usuarios))
	copy(copia, usuarios)
	return copia
}

func BuscarPorID(id int) (*Usuario, error) {
	for i := range usuarios {
		if usuarios[i].ID == id {
			return &usuarios[i], nil
		}
	}
	return nil, errors.New("usuario no encontrado")
}
