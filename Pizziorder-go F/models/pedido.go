package models

import (
	"errors"
	"fmt"
	"time"
)

// Calculable demuestra creación e implementación de interfaces.
type Calculable interface {
	CalcularTotal() float64
}

// Describible permite aplicar polimorfismo a distintos modelos.
type Describible interface {
	Descripcion() string
}

// Preparacion abstrae objetos capaces de informar tiempo de preparación.
type Preparacion interface {
	TiempoPreparacion() int
}

// Pedido contiene la información completa de una orden.
type Pedido struct {
	id        int
	cliente   *Cliente
	detalles  []DetallePedido
	fecha     time.Time
	estado    string
	descuento float64
}

func NuevoPedido(id int, cliente *Cliente) (*Pedido, error) {
	if id <= 0 {
		return nil, errors.New("el ID del pedido debe ser mayor que cero")
	}
	if cliente == nil {
		return nil, errors.New("el pedido debe tener un cliente válido")
	}

	p := &Pedido{
		id:      id,
		cliente: cliente,
		fecha:   time.Now(),
		estado:  "Recibido",
	}

	// PLUS CREATIVO: fidelización automática desde el cuarto pedido.
	if cliente.PedidosPrevios() >= 3 {
		p.descuento = 0.05
	}
	return p, nil
}

func (p *Pedido) ID() int            { return p.id }
func (p *Pedido) Cliente() *Cliente  { return p.cliente }
func (p *Pedido) Fecha() time.Time   { return p.fecha }
func (p *Pedido) Estado() string     { return p.estado }
func (p *Pedido) Descuento() float64 { return p.descuento }
func (p *Pedido) Detalles() []DetallePedido {
	copia := make([]DetallePedido, len(p.detalles))
	copy(copia, p.detalles)
	return copia
}

func (p *Pedido) SetEstado(estado string) error {
	estados := map[string]bool{
		"Recibido":       true,
		"En preparación": true,
		"Listo":          true,
		"Entregado":      true,
	}
	if !estados[estado] {
		return errors.New("estado de pedido no válido")
	}
	p.estado = estado
	return nil
}

func (p *Pedido) AgregarProducto(producto *Producto, cantidad int) error {
	detalle, err := NuevoDetallePedido(producto, cantidad)
	if err != nil {
		return err
	}
	p.detalles = append(p.detalles, *detalle)
	return nil
}

func (p *Pedido) TieneDetalles() bool { return len(p.detalles) > 0 }

func (p *Pedido) Subtotal() float64 {
	total := 0.0
	for _, d := range p.detalles {
		total += d.Subtotal()
	}
	return total
}

// CalcularTotal implementa la interfaz Calculable.
func (p *Pedido) CalcularTotal() float64 {
	return p.Subtotal() * (1 - p.descuento)
}

// TiempoPreparacion implementa la interfaz Preparacion.
func (p *Pedido) TiempoPreparacion() int {
	unidades := 0
	for _, d := range p.detalles {
		unidades += d.Cantidad()
	}
	if unidades == 0 {
		return 0
	}
	return 10 + unidades*4
}

// Descripcion implementa la interfaz Describible.
func (p *Pedido) Descripcion() string {
	return fmt.Sprintf("Pedido #%d | %s | %s | Total: $%.2f", p.id, p.cliente.Nombre(), p.estado, p.CalcularTotal())
}
