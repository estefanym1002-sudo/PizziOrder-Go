// Package api expone las funcionalidades principales de PizziOrder Pro
// mediante servicios web REST y serialización JSON usando la librería estándar.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"pizziorder-go/clientes"
	"pizziorder-go/concurrencia"
	"pizziorder-go/models"
	"pizziorder-go/pedidos"
	"pizziorder-go/productos"
	"pizziorder-go/reportes"
)

type Server struct {
	clientes  *clientes.Service
	productos *productos.Service
	pedidos   *pedidos.Service
}

func NuevoServer(cs *clientes.Service, ps *productos.Service, os *pedidos.Service) *Server {
	return &Server{clientes: cs, productos: ps, pedidos: os}
}

type productoJSON struct {
	ID        int     `json:"id"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
}
type clienteJSON struct {
	ID             int    `json:"id"`
	Nombre         string `json:"nombre"`
	Telefono       string `json:"telefono"`
	PedidosPrevios int    `json:"pedidos_previos"`
}
type detalleJSON struct {
	Producto productoJSON `json:"producto"`
	Cantidad int          `json:"cantidad"`
	Subtotal float64      `json:"subtotal"`
}
type pedidoJSON struct {
	ID                int           `json:"id"`
	Cliente           clienteJSON   `json:"cliente"`
	Detalles          []detalleJSON `json:"detalles"`
	Estado            string        `json:"estado"`
	Total             float64       `json:"total"`
	TiempoPreparacion int           `json:"tiempo_preparacion_min"`
}

func productoDTO(p *models.Producto) productoJSON {
	return productoJSON{p.ID(), p.Nombre(), p.Categoria(), p.Precio()}
}
func clienteDTO(c *models.Cliente) clienteJSON {
	return clienteJSON{c.ID(), c.Nombre(), c.Telefono(), c.PedidosPrevios()}
}
func pedidoDTO(p *models.Pedido) pedidoJSON {
	ds := make([]detalleJSON, 0, len(p.Detalles()))
	for _, d := range p.Detalles() {
		ds = append(ds, detalleJSON{productoDTO(d.Producto()), d.Cantidad(), d.Subtotal()})
	}
	return pedidoJSON{p.ID(), clienteDTO(p.Cliente()), ds, p.Estado(), p.CalcularTotal(), p.TiempoPreparacion()}
}

func responderJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
func responderError(w http.ResponseWriter, status int, err error) {
	responderJSON(w, status, map[string]string{"error": err.Error()})
}
func decodificar(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("JSON inválido: " + err.Error())
	}
	return nil
}

// Handler registra ocho servicios web principales y un endpoint informativo.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api", s.inicio)
	mux.HandleFunc("GET /api/clientes", s.listarClientes)           // 1
	mux.HandleFunc("POST /api/clientes", s.crearCliente)            // 2
	mux.HandleFunc("GET /api/productos", s.listarProductos)         // 3
	mux.HandleFunc("POST /api/productos", s.crearProducto)          // 4
	mux.HandleFunc("GET /api/pedidos", s.listarPedidos)             // 5
	mux.HandleFunc("POST /api/pedidos", s.crearPedido)              // 6
	mux.HandleFunc("PUT /api/pedidos/{id}/estado", s.cambiarEstado) // 7
	mux.HandleFunc("GET /api/reportes/resumen", s.resumen)          // 8
	return mux
}

func (s *Server) IniciarAsync(addr string) {
	go func() {
		log.Printf("API REST PizziOrder Pro disponible en http://localhost%s/api", addr)
		if err := http.ListenAndServe(addr, s.Handler()); err != nil {
			log.Printf("API finalizada: %v", err)
		}
	}()
}

func (s *Server) inicio(w http.ResponseWriter, _ *http.Request) {
	responderJSON(w, 200, map[string]any{"aplicacion": "PizziOrder Pro API", "version": "1.0", "formato": "JSON", "servicios": 8})
}
func (s *Server) listarClientes(w http.ResponseWriter, _ *http.Request) {
	lista := s.clientes.Listar()
	out := make([]clienteJSON, 0, len(lista))
	for _, c := range lista {
		out = append(out, clienteDTO(c))
	}
	responderJSON(w, 200, out)
}
func (s *Server) crearCliente(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"nombre"`
		Telefono string `json:"telefono"`
	}
	if err := decodificar(r, &in); err != nil {
		responderError(w, 400, err)
		return
	}
	c, err := s.clientes.Registrar(in.Name, in.Telefono)
	if err != nil {
		responderError(w, 400, err)
		return
	}
	responderJSON(w, 201, clienteDTO(c))
}
func (s *Server) listarProductos(w http.ResponseWriter, _ *http.Request) {
	lista := s.productos.Listar()
	out := make([]productoJSON, 0, len(lista))
	for _, p := range lista {
		out = append(out, productoDTO(p))
	}
	responderJSON(w, 200, out)
}
func (s *Server) crearProducto(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nombre    string  `json:"nombre"`
		Categoria string  `json:"categoria"`
		Precio    float64 `json:"precio"`
	}
	if err := decodificar(r, &in); err != nil {
		responderError(w, 400, err)
		return
	}
	p, err := s.productos.Registrar(in.Nombre, in.Categoria, in.Precio)
	if err != nil {
		responderError(w, 400, err)
		return
	}
	responderJSON(w, 201, productoDTO(p))
}
func (s *Server) listarPedidos(w http.ResponseWriter, _ *http.Request) {
	lista := s.pedidos.Listar()
	out := make([]pedidoJSON, 0, len(lista))
	for _, p := range lista {
		out = append(out, pedidoDTO(p))
	}
	responderJSON(w, 200, out)
}
func (s *Server) crearPedido(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClienteID int `json:"cliente_id"`
		Items     []struct {
			ProductoID int `json:"producto_id"`
			Cantidad   int `json:"cantidad"`
		} `json:"items"`
	}
	if err := decodificar(r, &in); err != nil {
		responderError(w, 400, err)
		return
	}
	c, err := s.clientes.BuscarPorID(in.ClienteID)
	if err != nil {
		responderError(w, 404, err)
		return
	}
	p, err := s.pedidos.Crear(c)
	if err != nil {
		responderError(w, 400, err)
		return
	}
	for _, item := range in.Items {
		prod, e := s.productos.BuscarPorID(item.ProductoID)
		if e != nil {
			responderError(w, 404, e)
			return
		}
		if e = p.AgregarProducto(prod, item.Cantidad); e != nil {
			responderError(w, 400, e)
			return
		}
	}
	if err = s.pedidos.Confirmar(p); err != nil {
		responderError(w, 400, err)
		return
	}
	procesos := concurrencia.ProcesarPedido(p.ID())
	responderJSON(w, 201, map[string]any{"pedido": pedidoDTO(p), "procesamiento_concurrente": procesos})
}
func (s *Server) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderError(w, 400, errors.New("ID inválido"))
		return
	}
	var in struct {
		Estado string `json:"estado"`
	}
	if err = decodificar(r, &in); err != nil {
		responderError(w, 400, err)
		return
	}
	in.Estado = strings.TrimSpace(in.Estado)
	if err = s.pedidos.CambiarEstado(id, in.Estado); err != nil {
		responderError(w, 400, err)
		return
	}
	p, _ := s.pedidos.BuscarPorID(id)
	responderJSON(w, 200, pedidoDTO(p))
}
func (s *Server) resumen(w http.ResponseWriter, _ *http.Request) {
	r := reportes.GenerarResumen(s.pedidos.Listar())
	responderJSON(w, 200, map[string]any{"total_pedidos": r.TotalPedidos, "total_facturado": r.TotalFacturado, "ticket_promedio": r.TicketPromedio, "producto_estrella": r.ProductoEstrella, "unidades_estrella": r.UnidadesEstrella})
}
