package productos

import (
	"errors"
	"pizziorder-go/models"
	"sync"
)

// Service centraliza el CRUD de productos.
type Service struct {
	mu          sync.RWMutex
	productos   []*models.Producto
	siguienteID int
}

func NuevoService() *Service {
	return &Service{siguienteID: 1}
}

func (s *Service) Registrar(nombre, categoria string, precio float64) (*models.Producto, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	producto, err := models.NuevoProducto(s.siguienteID, nombre, categoria, precio)
	if err != nil {
		return nil, err
	}
	s.productos = append(s.productos, producto)
	s.siguienteID++
	return producto, nil
}

func (s *Service) BuscarPorID(id int) (*models.Producto, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.productos {
		if p.ID() == id {
			return p, nil
		}
	}
	return nil, errors.New("producto no encontrado")
}

func (s *Service) ActualizarNombre(id int, nombre string) error {
	p, err := s.BuscarPorID(id)
	if err != nil {
		return err
	}
	return p.SetNombre(nombre)
}

func (s *Service) ActualizarCategoria(id int, categoria string) error {
	p, err := s.BuscarPorID(id)
	if err != nil {
		return err
	}
	return p.SetCategoria(categoria)
}

func (s *Service) ActualizarPrecio(id int, precio float64) error {
	p, err := s.BuscarPorID(id)
	if err != nil {
		return err
	}
	return p.SetPrecio(precio)
}

func (s *Service) Eliminar(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.productos {
		if p.ID() == id {
			s.productos = append(s.productos[:i], s.productos[i+1:]...)
			return nil
		}
	}
	return errors.New("producto no encontrado")
}

func (s *Service) Listar() []*models.Producto {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copia := make([]*models.Producto, len(s.productos))
	copy(copia, s.productos)
	return copia
}

// CargarCatalogoInicial carga el menú base de productos de la pizzería.
func (s *Service) CargarCatalogoInicial() {
	iniciales := []struct {
		nombre, categoria string
		precio            float64
	}{
		{"Pizza Margarita", "Pizza", 8.50},
		{"Pizza Pepperoni", "Pizza", 10.00},
		{"Pizza Suprema", "Pizza", 12.50},
		{"Pizza Hawaiana", "Pizza", 10.75},
		{"Cola 500 ml", "Bebida", 1.75},
		{"Limonada", "Bebida", 2.25},
		{"Brownie", "Postre", 3.50},
	}
	for _, x := range iniciales {
		_, _ = s.Registrar(x.nombre, x.categoria, x.precio)
	}
}
