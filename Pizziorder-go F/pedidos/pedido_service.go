package pedidos

import (
	"errors"
	"pizziorder-go/models"
	"sort"
	"sync"
)

// Service administra el ciclo de vida de los pedidos.
type Service struct {
	mu          sync.RWMutex
	pedidos     []*models.Pedido
	siguienteID int
}

func NuevoService() *Service {
	return &Service{siguienteID: 1001}
}

func (s *Service) Crear(cliente *models.Cliente) (*models.Pedido, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pedido, err := models.NuevoPedido(s.siguienteID, cliente)
	if err != nil {
		return nil, err
	}
	s.siguienteID++
	return pedido, nil
}

// Confirmar evita guardar pedidos vacíos y actualiza la fidelidad del cliente.
func (s *Service) Confirmar(pedido *models.Pedido) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if pedido == nil {
		return errors.New("pedido inválido")
	}
	if !pedido.TieneDetalles() {
		return errors.New("no se puede confirmar un pedido sin productos")
	}
	s.pedidos = append(s.pedidos, pedido)
	pedido.Cliente().RegistrarPedido()
	return nil
}

func (s *Service) BuscarPorID(id int) (*models.Pedido, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.pedidos {
		if p.ID() == id {
			return p, nil
		}
	}
	return nil, errors.New("pedido no encontrado")
}

func (s *Service) CambiarEstado(id int, estado string) error {
	p, err := s.BuscarPorID(id)
	if err != nil {
		return err
	}
	return p.SetEstado(estado)
}

func (s *Service) Listar() []*models.Pedido {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copia := make([]*models.Pedido, len(s.pedidos))
	copy(copia, s.pedidos)
	return copia
}

// OrdenadosPorTotal reproduce una consulta útil del proyecto original,
// ahora realizada con slices y funciones de Go.
func (s *Service) OrdenadosPorTotal() []*models.Pedido {
	copia := s.Listar()
	sort.Slice(copia, func(i, j int) bool {
		return copia[i].CalcularTotal() > copia[j].CalcularTotal()
	})
	return copia
}
