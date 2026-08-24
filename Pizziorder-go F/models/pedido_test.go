package models

import "testing"

func TestPedidoCalculaTotal(t *testing.T) {
	c, _ := NuevoCliente(1, "Cliente Test", "0991234567")
	p, _ := NuevoProducto(1, "Pizza Test", "Pizza", 10)
	pedido, _ := NuevoPedido(1001, c)
	if err := pedido.AgregarProducto(p, 2); err != nil {
		t.Fatal(err)
	}
	if got := pedido.CalcularTotal(); got != 20 {
		t.Fatalf("total esperado 20, obtenido %.2f", got)
	}
}
