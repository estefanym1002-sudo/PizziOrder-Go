package clientes

import (
	"errors"
	"pizziorder-go/models"
	"sync"
)

// Service administra clientes sin exponer directamente el slice interno.
type Service struct {
	mu          sync.RWMutex
	clientes    []*models.Cliente
	siguienteID int
}

func NuevoService() *Service {
	return &Service{siguienteID: 1}
}

func (s *Service) Registrar(nombre, telefono string) (*models.Cliente, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cliente, err := models.NuevoCliente(s.siguienteID, nombre, telefono)
	if err != nil {
		return nil, err
	}
	s.clientes = append(s.clientes, cliente)
	s.siguienteID++
	return cliente, nil
}

func (s *Service) BuscarPorID(id int) (*models.Cliente, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.clientes {
		if c.ID() == id {
			return c, nil
		}
	}
	return nil, errors.New("cliente no encontrado")
}

func (s *Service) ActualizarNombre(id int, nombre string) error {
	cliente, err := s.BuscarPorID(id)
	if err != nil {
		return err
	}
	return cliente.SetNombre(nombre)
}

func (s *Service) ActualizarTelefono(id int, telefono string) error {
	cliente, err := s.BuscarPorID(id)
	if err != nil {
		return err
	}
	return cliente.SetTelefono(telefono)
}

func (s *Service) Listar() []*models.Cliente {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copia := make([]*models.Cliente, len(s.clientes))
	copy(copia, s.clientes)
	return copia
}
