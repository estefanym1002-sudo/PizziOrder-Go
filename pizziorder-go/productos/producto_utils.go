package productos

import (
	"fmt"
	"pizziorder-go/models"
	"strings"
)

func MostrarTabla(lista []*models.Producto) {
	fmt.Println("\n---------------- PRODUCTOS ----------------")
	if len(lista) == 0 {
		fmt.Println("No hay productos registrados.")
		return
	}
	fmt.Printf("%-4s %-24s %-14s %8s\n", "ID", "PRODUCTO", "CATEGORÍA", "PRECIO")
	fmt.Println(strings.Repeat("-", 56))
	for _, p := range lista {
		fmt.Printf("%-4d %-24s %-14s $%7.2f\n", p.ID(), p.Nombre(), p.Categoria(), p.Precio())
	}
}
