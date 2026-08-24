package models

import (
	"errors"
	"fmt"
)

// DetallePedido relaciona un producto con la cantidad solicitada.
type DetallePedido struct {
	producto *Producto
	cantidad int
}

func NuevoDetallePedido(producto *Producto, cantidad int) (*DetallePedido, error) {
	if producto == nil {
		return nil, errors.New("el producto no existe")
	}
	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor que cero")
	}
	return &DetallePedido{producto: producto, cantidad: cantidad}, nil
}

func (d DetallePedido) Producto() *Producto { return d.producto }
func (d DetallePedido) Cantidad() int       { return d.cantidad }
func (d DetallePedido) Subtotal() float64   { return d.producto.Precio() * float64(d.cantidad) }

func (d DetallePedido) Descripcion() string {
	return fmt.Sprintf("%dx %s = $%.2f", d.cantidad, d.producto.Nombre(), d.Subtotal())
}
