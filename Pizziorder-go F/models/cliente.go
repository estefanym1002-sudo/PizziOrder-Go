package models

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Cliente almacena los datos del comprador usando campos privados.
type Cliente struct {
	id             int
	nombre         string
	telefono       string
	pedidosPrevios int
}

func NuevoCliente(id int, nombre, telefono string) (*Cliente, error) {
	if id <= 0 {
		return nil, errors.New("el ID del cliente debe ser mayor que cero")
	}
	c := &Cliente{id: id}
	if err := c.SetNombre(nombre); err != nil {
		return nil, err
	}
	if err := c.SetTelefono(telefono); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Cliente) ID() int             { return c.id }
func (c *Cliente) Nombre() string      { return c.nombre }
func (c *Cliente) Telefono() string    { return c.telefono }
func (c *Cliente) PedidosPrevios() int { return c.pedidosPrevios }

func (c *Cliente) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if len([]rune(nombre)) < 3 {
		return errors.New("el nombre debe contener al menos 3 caracteres")
	}
	c.nombre = nombre
	return nil
}

func (c *Cliente) SetTelefono(telefono string) error {
	telefono = strings.TrimSpace(telefono)
	if len(telefono) < 7 {
		return errors.New("el teléfono debe tener al menos 7 dígitos")
	}
	for _, r := range telefono {
		if !unicode.IsDigit(r) && r != '+' && r != '-' && r != ' ' {
			return errors.New("el teléfono contiene caracteres no válidos")
		}
	}
	c.telefono = telefono
	return nil
}

// RegistrarPedido mantiene el contador de fidelidad encapsulado.
func (c *Cliente) RegistrarPedido() {
	c.pedidosPrevios++
}

func (c *Cliente) Descripcion() string {
	return fmt.Sprintf("%s | Tel: %s | Pedidos: %d", c.nombre, c.telefono, c.pedidosPrevios)
}
