package pedidos

import (
	"fmt"
	"pizziorder-go/models"
	"strings"
)

func MostrarTabla(lista []*models.Pedido) {
	fmt.Println("\n---------------- PEDIDOS ----------------")
	if len(lista) == 0 {
		fmt.Println("No hay pedidos registrados.")
		return
	}
	fmt.Printf("%-8s %-22s %-18s %-10s %-8s\n", "PEDIDO", "CLIENTE", "ESTADO", "TOTAL", "MIN")
	fmt.Println(strings.Repeat("-", 73))
	for _, p := range lista {
		fmt.Printf("#%-7d %-22s %-18s $%-9.2f %-8d\n", p.ID(), p.Cliente().Nombre(), p.Estado(), p.CalcularTotal(), p.TiempoPreparacion())
	}
}

// ImprimirTicket es uno de los extras creativos del proyecto.
func ImprimirTicket(p *models.Pedido) {
	fmt.Println("\n================================================")
	fmt.Println("              PIZZIORDER PRO")
	fmt.Println("              TICKET DIGITAL")
	fmt.Println("================================================")
	fmt.Printf("Pedido:  #%d\n", p.ID())
	fmt.Printf("Cliente: %s\n", p.Cliente().Nombre())
	fmt.Printf("Fecha:   %s\n", p.Fecha().Format("02/01/2006 15:04"))
	fmt.Println("------------------------------------------------")
	for _, d := range p.Detalles() {
		fmt.Println(d.Descripcion())
	}
	fmt.Println("------------------------------------------------")
	fmt.Printf("Subtotal:                 $%.2f\n", p.Subtotal())
	if p.Descuento() > 0 {
		fmt.Printf("Cliente frecuente (%.0f%%):   -$%.2f\n", p.Descuento()*100, p.Subtotal()*p.Descuento())
	}
	fmt.Printf("TOTAL:                    $%.2f\n", p.CalcularTotal())
	fmt.Printf("Tiempo estimado:          %d min\n", p.TiempoPreparacion())
	fmt.Printf("Estado:                    %s\n", p.Estado())
	fmt.Println("================================================")
	fmt.Println("     ¡Gracias por elegir PizziOrder Pro!")
	fmt.Println("================================================")
}
