// Package usuarios gestiona el registro de lectores.
package usuarios

import (
	"fmt"
	"strings"
	"time"

	"github.com/edwardguarderas2infoa-spec/gestion-ebooks/errores"
)

// Usuario tiene campos privados; se crea solo con NuevoUsuario.
type Usuario struct {
	id       int
	nombre   string
	correo   string
	registro time.Time
}

func (u *Usuario) ID() int             { return u.id }
func (u *Usuario) Nombre() string      { return u.nombre }
func (u *Usuario) Correo() string      { return u.correo }
func (u *Usuario) Registro() time.Time { return u.registro }

// NuevoUsuario valida los datos antes de crear el usuario.
func NuevoUsuario(id int, nombre, correo string) (*Usuario, error) {
	nombre = strings.TrimSpace(nombre)
	correo = strings.ToLower(strings.TrimSpace(correo))
	if nombre == "" {
		return nil, errores.Validacion("nombre", "no puede estar vacío")
	}
	if !strings.Contains(correo, "@") || !strings.Contains(correo, ".") {
		return nil, errores.Validacion("correo", "debe tener formato usuario@dominio.com")
	}
	return &Usuario{id: id, nombre: nombre, correo: correo, registro: time.Now()}, nil
}

// Registro guarda los usuarios. Tiene un método BuscarPorID, así que cumple
// la interfaz que pide el módulo biblioteca sin que ese módulo conozca este tipo.
type Registro struct {
	usuarios    []*Usuario
	siguienteID int
}

func NuevoRegistro() *Registro {
	return &Registro{siguienteID: 1}
}

// Registrar crea el usuario y rechaza correos repetidos.
func (r *Registro) Registrar(nombre, correo string) (*Usuario, error) {
	nuevo, err := NuevoUsuario(r.siguienteID, nombre, correo)
	if err != nil {
		return nil, fmt.Errorf("registrar usuario: %w", err)
	}
	for _, u := range r.usuarios {
		if u.correo == nuevo.correo {
			return nil, fmt.Errorf("correo %s: %w", nuevo.correo, errores.ErrDuplicado)
		}
	}
	r.siguienteID++
	r.usuarios = append(r.usuarios, nuevo)
	return nuevo, nil
}

func (r *Registro) BuscarPorID(id int) (*Usuario, error) {
	for _, u := range r.usuarios {
		if u.id == id {
			return u, nil
		}
	}
	return nil, fmt.Errorf("usuario con ID %d: %w", id, errores.ErrNoEncontrado)
}

func (r *Registro) Listar() []*Usuario {
	copia := make([]*Usuario, len(r.usuarios))
	copy(copia, r.usuarios)
	return copia
}
