package main

import (
	"fmt"
	"pizziorder-go/api"
	"pizziorder-go/clientes"
	"pizziorder-go/models"
	"pizziorder-go/pedidos"
	"pizziorder-go/productos"
	"pizziorder-go/reportes"
	"pizziorder-go/utilidades"
	"sort"
	"strings"
)

var clienteService = clientes.NuevoService()
var productoService = productos.NuevoService()
var pedidoService = pedidos.NuevoService()

func main() {
	productoService.CargarCatalogoInicial()

	// Unidad 4: la API REST se ejecuta concurrentemente con el menú de consola.
	apiServer := api.NuevoServer(clienteService, productoService, pedidoService)
	apiServer.IniciarAsync(":8080")
	utilidades.Banner()
	fmt.Println("Bienvenido a PizziOrder Pro. Gestiona clientes, productos y pedidos de forma rápida y sencilla.")

	for {
		fmt.Println("\n================ MENÚ PRINCIPAL ================")
		fmt.Println("1. Gestión de clientes")
		fmt.Println("2. Gestión de productos")
		fmt.Println("3. Crear nuevo pedido")
		fmt.Println("4. Gestión y consulta de pedidos")
		fmt.Println("5. Pizzi Insights - reportes y estadísticas")
		fmt.Println("6. Pizzi Suggest - recomendación del día")
		fmt.Println("0. Salir")

		switch utilidades.LeerTexto("Seleccione una opción: ") {
		case "1":
			menuClientes()
		case "2":
			menuProductos()
		case "3":
			crearPedido()
		case "4":
			menuPedidos()
		case "5":
			menuReportes()
		case "6":
			pizziSuggest()
		case "0":
			fmt.Println("\nPizziOrder Pro finalizado correctamente. ¡Hasta pronto!")
			return
		default:
			fmt.Println("Opción inválida. Intente nuevamente.")
		}
	}
}

func menuClientes() {
	for {
		fmt.Println("\n========== GESTIÓN DE CLIENTES ==========")
		fmt.Println("1. Ver clientes")
		fmt.Println("2. Registrar cliente")
		fmt.Println("3. Actualizar cliente")
		fmt.Println("0. Volver")
		switch utilidades.LeerTexto("Seleccione: ") {
		case "1":
			clientes.MostrarTabla(clienteService.Listar())
			utilidades.Pausa()
		case "2":
			nombre := utilidades.LeerTexto("Nombre completo: ")
			telefono := utilidades.LeerTexto("Teléfono: ")
			if _, err := clienteService.Registrar(nombre, telefono); err != nil {
				utilidades.Error(err)
			} else {
				utilidades.Exito("Cliente registrado correctamente.")
			}
			utilidades.Pausa()
		case "3":
			actualizarCliente()
			utilidades.Pausa()
		case "0":
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

func actualizarCliente() {
	clientes.MostrarTabla(clienteService.Listar())
	id, err := utilidades.LeerEntero("ID del cliente: ")
	if err != nil {
		utilidades.Error(err)
		return
	}
	fmt.Println("1. Cambiar nombre")
	fmt.Println("2. Cambiar teléfono")
	switch utilidades.LeerTexto("Opción: ") {
	case "1":
		err = clienteService.ActualizarNombre(id, utilidades.LeerTexto("Nuevo nombre: "))
	case "2":
		err = clienteService.ActualizarTelefono(id, utilidades.LeerTexto("Nuevo teléfono: "))
	default:
		fmt.Println("Opción inválida.")
		return
	}
	if err != nil {
		utilidades.Error(err)
		return
	}
	utilidades.Exito("Cliente actualizado correctamente.")
}

func menuProductos() {
	for {
		fmt.Println("\n========== GESTIÓN DE PRODUCTOS ==========")
		fmt.Println("1. Ver productos")
		fmt.Println("2. Registrar producto")
		fmt.Println("3. Actualizar producto")
		fmt.Println("4. Eliminar producto")
		fmt.Println("0. Volver")
		switch utilidades.LeerTexto("Seleccione: ") {
		case "1":
			productos.MostrarTabla(productoService.Listar())
			utilidades.Pausa()
		case "2":
			registrarProducto()
			utilidades.Pausa()
		case "3":
			actualizarProducto()
			utilidades.Pausa()
		case "4":
			eliminarProducto()
			utilidades.Pausa()
		case "0":
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

func registrarProducto() {
	nombre := utilidades.LeerTexto("Nombre: ")
	categoria := utilidades.LeerTexto("Categoría: ")
	precio, err := utilidades.LeerDecimal("Precio: $")
	if err != nil {
		utilidades.Error(err)
		return
	}
	if _, err = productoService.Registrar(nombre, categoria, precio); err != nil {
		utilidades.Error(err)
		return
	}
	utilidades.Exito("Producto registrado correctamente.")
}

func actualizarProducto() {
	productos.MostrarTabla(productoService.Listar())
	id, err := utilidades.LeerEntero("ID del producto: ")
	if err != nil {
		utilidades.Error(err)
		return
	}
	fmt.Println("1. Cambiar nombre")
	fmt.Println("2. Cambiar categoría")
	fmt.Println("3. Cambiar precio")
	switch utilidades.LeerTexto("Opción: ") {
	case "1":
		err = productoService.ActualizarNombre(id, utilidades.LeerTexto("Nuevo nombre: "))
	case "2":
		err = productoService.ActualizarCategoria(id, utilidades.LeerTexto("Nueva categoría: "))
	case "3":
		var precio float64
		precio, err = utilidades.LeerDecimal("Nuevo precio: $")
		if err == nil {
			err = productoService.ActualizarPrecio(id, precio)
		}
	default:
		fmt.Println("Opción inválida.")
		return
	}
	if err != nil {
		utilidades.Error(err)
		return
	}
	utilidades.Exito("Producto actualizado correctamente.")
}

func eliminarProducto() {
	productos.MostrarTabla(productoService.Listar())
	id, err := utilidades.LeerEntero("ID del producto a eliminar: ")
	if err != nil {
		utilidades.Error(err)
		return
	}
	if err = productoService.Eliminar(id); err != nil {
		utilidades.Error(err)
		return
	}
	utilidades.Exito("Producto eliminado correctamente.")
}

func crearPedido() {
	fmt.Println("\n================ NUEVO PEDIDO ================")
	if len(clienteService.Listar()) == 0 {
		utilidades.Info("Primero debe registrar al menos un cliente.")
		utilidades.Pausa()
		return
	}
	clientes.MostrarTabla(clienteService.Listar())
	idCliente, err := utilidades.LeerEntero("ID del cliente: ")
	if err != nil {
		utilidades.Error(err)
		utilidades.Pausa()
		return
	}
	cliente, err := clienteService.BuscarPorID(idCliente)
	if err != nil {
		utilidades.Error(err)
		utilidades.Pausa()
		return
	}

	pedido, err := pedidoService.Crear(cliente)
	if err != nil {
		utilidades.Error(err)
		utilidades.Pausa()
		return
	}

	for {
		productos.MostrarTabla(productoService.Listar())
		idProducto, err := utilidades.LeerEntero("ID del producto (0 para terminar): ")
		if err != nil {
			utilidades.Error(err)
			continue
		}
		if idProducto == 0 {
			break
		}
		producto, err := productoService.BuscarPorID(idProducto)
		if err != nil {
			utilidades.Error(err)
			continue
		}
		cantidad, err := utilidades.LeerEntero("Cantidad: ")
		if err != nil {
			utilidades.Error(err)
			continue
		}
		if err = pedido.AgregarProducto(producto, cantidad); err != nil {
			utilidades.Error(err)
			continue
		}
		utilidades.Exito("Producto agregado al pedido.")
	}

	if err = pedidoService.Confirmar(pedido); err != nil {
		utilidades.Error(err)
		utilidades.Pausa()
		return
	}
	utilidades.Exito("Pedido confirmado.")
	pedidos.ImprimirTicket(pedido)
	utilidades.Pausa()
}

func menuPedidos() {
	for {
		fmt.Println("\n========== GESTIÓN DE PEDIDOS ==========")
		fmt.Println("1. Ver todos los pedidos")
		fmt.Println("2. Ver pedidos por mayor total")
		fmt.Println("3. Ver ticket de un pedido")
		fmt.Println("4. Cambiar estado de un pedido")
		fmt.Println("0. Volver")
		switch utilidades.LeerTexto("Seleccione: ") {
		case "1":
			pedidos.MostrarTabla(pedidoService.Listar())
			utilidades.Pausa()
		case "2":
			pedidos.MostrarTabla(pedidoService.OrdenadosPorTotal())
			utilidades.Pausa()
		case "3":
			verTicket()
			utilidades.Pausa()
		case "4":
			cambiarEstado()
			utilidades.Pausa()
		case "0":
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

func verTicket() {
	pedidos.MostrarTabla(pedidoService.Listar())
	id, err := utilidades.LeerEntero("Número de pedido: ")
	if err != nil {
		utilidades.Error(err)
		return
	}
	pedido, err := pedidoService.BuscarPorID(id)
	if err != nil {
		utilidades.Error(err)
		return
	}
	pedidos.ImprimirTicket(pedido)
}

func cambiarEstado() {
	pedidos.MostrarTabla(pedidoService.Listar())
	id, err := utilidades.LeerEntero("Número de pedido: ")
	if err != nil {
		utilidades.Error(err)
		return
	}
	fmt.Println("1. Recibido")
	fmt.Println("2. En preparación")
	fmt.Println("3. Listo")
	fmt.Println("4. Entregado")
	estados := map[string]string{"1": "Recibido", "2": "En preparación", "3": "Listo", "4": "Entregado"}
	estado, ok := estados[utilidades.LeerTexto("Nuevo estado: ")]
	if !ok {
		fmt.Println("Opción inválida.")
		return
	}
	if err = pedidoService.CambiarEstado(id, estado); err != nil {
		utilidades.Error(err)
		return
	}
	utilidades.Exito("Estado actualizado correctamente.")
}

func menuReportes() {
	for {
		fmt.Println("\n========== REPORTES ==========")
		fmt.Println("1. Pizzi Insights")
		fmt.Println("2. Top 3 clientes con más pedidos")
		fmt.Println("3. Pedidos ordenados por total")
		fmt.Println("0. Volver")
		switch utilidades.LeerTexto("Seleccione: ") {
		case "1":
			reportes.MostrarPizziInsights(pedidoService.Listar())
			utilidades.Pausa()
		case "2":
			reportes.MostrarTopClientes(clienteService.Listar())
			utilidades.Pausa()
		case "3":
			pedidos.MostrarTabla(pedidoService.OrdenadosPorTotal())
			utilidades.Pausa()
		case "0":
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

// pizziSuggest recomienda una pizza sin aleatoriedad: elige la de mejor relación
// entre precio y orden alfabético dentro de las pizzas, para que sea reproducible.
func pizziSuggest() {
	var pizzas []*models.Producto
	for _, p := range productoService.Listar() {
		if strings.EqualFold(p.Categoria(), "Pizza") {
			pizzas = append(pizzas, p)
		}
	}
	if len(pizzas) == 0 {
		fmt.Println("No hay pizzas disponibles para recomendar.")
		utilidades.Pausa()
		return
	}
	sort.Slice(pizzas, func(i, j int) bool {
		if pizzas[i].Precio() == pizzas[j].Precio() {
			return pizzas[i].Nombre() < pizzas[j].Nombre()
		}
		return pizzas[i].Precio() < pizzas[j].Precio()
	})
	recomendada := pizzas[0]
	fmt.Println("\n========== PIZZI SUGGEST ==========")
	fmt.Println("Recomendación del día:")
	fmt.Printf("🍕 %s - $%.2f\n", recomendada.Nombre(), recomendada.Precio())
	fmt.Println("Una opción ideal para disfrutar PizziOrder Pro.")
	utilidades.Pausa()
}

// Funciones polimórficas: reciben interfaces y no tipos concretos.
func mostrarDescripcion(d models.Describible) { fmt.Println("Descripción:", d.Descripcion()) }
func mostrarTotal(c models.Calculable) {
	fmt.Printf("Total mediante Calculable: $%.2f\n", c.CalcularTotal())
}
func mostrarTiempo(p models.Preparacion) {
	fmt.Printf("Tiempo mediante Preparacion: %d min\n", p.TiempoPreparacion())
}
