// Package concurrencia contiene ejemplos prácticos de goroutines y canales
// aplicados al procesamiento de pedidos de PizziOrder Pro.
package concurrencia

import (
	"fmt"
	"sync"
	"time"
)

// ResultadoProceso representa el resultado de una tarea concurrente.
type ResultadoProceso struct {
	Tarea   string `json:"tarea"`
	Mensaje string `json:"mensaje"`
}

// ProcesarPedido ejecuta tareas independientes mediante goroutines y reúne
// sus resultados a través de un canal. Las pausas son breves para permitir
// demostrar concurrencia sin ralentizar la aplicación.
func ProcesarPedido(id int) []ResultadoProceso {
	tareas := []string{"validación de orden", "notificación a cocina", "estimación de preparación"}
	resultados := make(chan ResultadoProceso, len(tareas))
	var wg sync.WaitGroup

	for _, tarea := range tareas {
		wg.Add(1)
		go func(nombre string) {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			resultados <- ResultadoProceso{Tarea: nombre, Mensaje: fmt.Sprintf("Pedido #%d: %s completada", id, nombre)}
		}(tarea)
	}

	go func() {
		wg.Wait()
		close(resultados)
	}()

	salida := make([]ResultadoProceso, 0, len(tareas))
	for r := range resultados {
		salida = append(salida, r)
	}
	return salida
}
