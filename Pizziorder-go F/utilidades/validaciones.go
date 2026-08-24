package utilidades

import (
	"errors"
	"strings"
)

func ValidarNoVacio(valor, campo string) error {
	if strings.TrimSpace(valor) == "" {
		return errors.New(campo + " no puede estar vacío")
	}
	return nil
}

func ValidarOpcion(opcion string, permitidas ...string) error {
	for _, p := range permitidas {
		if opcion == p {
			return nil
		}
	}
	return errors.New("opción inválida")
}
