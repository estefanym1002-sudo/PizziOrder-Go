package models

import "testing"

func TestProductoRechazaPrecioInvalido(t *testing.T) {
	p, err := NuevoProducto(1, "Pizza Test", "Pizza", 10)
	if err != nil {
		t.Fatalf("no se pudo crear producto: %v", err)
	}
	if err := p.SetPrecio(-5); err == nil {
		t.Fatal("se esperaba error para precio negativo")
	}
	if p.Precio() != 10 {
		t.Fatalf("el precio no debía cambiar; obtuvo %.2f", p.Precio())
	}
}

func TestDetalleRechazaCantidadCero(t *testing.T) {
	p, _ := NuevoProducto(1, "Pizza Test", "Pizza", 10)
	if _, err := NuevoDetallePedido(p, 0); err == nil {
		t.Fatal("se esperaba error para cantidad cero")
	}
}
