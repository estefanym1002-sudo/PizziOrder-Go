package clientes

import (
	"fmt"
	"pizziorder-go/models"
	"strings"
)

// MostrarTabla imprime clientes en un formato legible y profesional.
func MostrarTabla(lista []*models.Cliente) {
	fmt.Println("\n---------------- CLIENTES ----------------")
	if len(lista) == 0 {
		fmt.Println("No hay clientes registrados.")
		return
	}
	fmt.Printf("%-4s %-25s %-15s %-8s\n", "ID", "NOMBRE", "TELÉFONO", "PEDIDOS")
	fmt.Println(strings.Repeat("-", 58))
	for _, c := range lista {
		fmt.Printf("%-4d %-25s %-15s %-8d\n", c.ID(), c.Nombre(), c.Telefono(), c.PedidosPrevios())
	}
}
