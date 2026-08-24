package reportes

import (
	"fmt"
	"pizziorder-go/models"
	"sort"
)

// ResumenVentas contiene indicadores básicos de Pizzi Insights.
type ResumenVentas struct {
	TotalPedidos     int
	TotalFacturado   float64
	TicketPromedio   float64
	ProductoEstrella string
	UnidadesEstrella int
}

// GenerarResumen aplica cálculos sobre los pedidos sin utilizar SQL.
func GenerarResumen(pedidos []*models.Pedido) ResumenVentas {
	resumen := ResumenVentas{TotalPedidos: len(pedidos), ProductoEstrella: "Sin datos"}
	conteo := make(map[string]int)

	for _, pedido := range pedidos {
		resumen.TotalFacturado += pedido.CalcularTotal()
		for _, detalle := range pedido.Detalles() {
			conteo[detalle.Producto().Nombre()] += detalle.Cantidad()
		}
	}

	if resumen.TotalPedidos > 0 {
		resumen.TicketPromedio = resumen.TotalFacturado / float64(resumen.TotalPedidos)
	}

	for nombre, cantidad := range conteo {
		if cantidad > resumen.UnidadesEstrella {
			resumen.ProductoEstrella = nombre
			resumen.UnidadesEstrella = cantidad
		}
	}
	return resumen
}

func MostrarPizziInsights(pedidos []*models.Pedido) {
	r := GenerarResumen(pedidos)
	fmt.Println("\n========== PIZZI INSIGHTS ==========")
	fmt.Printf("Pedidos registrados : %d\n", r.TotalPedidos)
	fmt.Printf("Ventas acumuladas    : $%.2f\n", r.TotalFacturado)
	fmt.Printf("Ticket promedio      : $%.2f\n", r.TicketPromedio)
	fmt.Printf("Producto estrella    : %s", r.ProductoEstrella)
	if r.UnidadesEstrella > 0 {
		fmt.Printf(" (%d unidades)", r.UnidadesEstrella)
	}
	fmt.Println()
}

// TopClientes devuelve hasta tres clientes con más pedidos.
func TopClientes(clientes []*models.Cliente) []*models.Cliente {
	copia := make([]*models.Cliente, len(clientes))
	copy(copia, clientes)
	sort.Slice(copia, func(i, j int) bool {
		return copia[i].PedidosPrevios() > copia[j].PedidosPrevios()
	})
	if len(copia) > 3 {
		return copia[:3]
	}
	return copia
}

func MostrarTopClientes(clientes []*models.Cliente) {
	fmt.Println("\n========== TOP 3 CLIENTES ==========")
	top := TopClientes(clientes)
	if len(top) == 0 {
		fmt.Println("Aún no existen clientes registrados.")
		return
	}
	for i, c := range top {
		fmt.Printf("%d. %-25s %d pedido(s)\n", i+1, c.Nombre(), c.PedidosPrevios())
	}
}
