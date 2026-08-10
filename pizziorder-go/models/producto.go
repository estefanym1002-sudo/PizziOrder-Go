package models

import (
	"errors"
	"fmt"
	"strings"
)

// Producto representa un artículo disponible en PizziOrder Pro.
// Sus campos son privados para aplicar encapsulación.
type Producto struct {
	id        int
	nombre    string
	categoria string
	precio    float64
}

// NuevoProducto funciona como constructor y obliga a validar los datos.
func NuevoProducto(id int, nombre, categoria string, precio float64) (*Producto, error) {
	if id <= 0 {
		return nil, errors.New("el ID del producto debe ser mayor que cero")
	}

	p := &Producto{id: id}
	if err := p.SetNombre(nombre); err != nil {
		return nil, err
	}
	if err := p.SetCategoria(categoria); err != nil {
		return nil, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return nil, err
	}
	return p, nil
}

// Getters: permiten leer los atributos privados sin exponerlos directamente.
func (p *Producto) ID() int           { return p.id }
func (p *Producto) Nombre() string    { return p.nombre }
func (p *Producto) Categoria() string { return p.categoria }
func (p *Producto) Precio() float64   { return p.precio }

// SetNombre valida el nuevo nombre antes de modificar el atributo privado.
func (p *Producto) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if len(nombre) < 3 {
		return errors.New("el nombre del producto debe tener al menos 3 caracteres")
	}
	p.nombre = nombre
	return nil
}

// SetCategoria evita guardar categorías vacías.
func (p *Producto) SetCategoria(categoria string) error {
	categoria = strings.TrimSpace(categoria)
	if categoria == "" {
		return errors.New("la categoría no puede estar vacía")
	}
	p.categoria = categoria
	return nil
}

// SetPrecio impide precios inválidos o negativos.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}
	p.precio = precio
	return nil
}

// Descripcion permite que Producto implemente la interfaz Describible.
func (p *Producto) Descripcion() string {
	return fmt.Sprintf("%s | %s | $%.2f", p.nombre, p.categoria, p.precio)
}
