package api

import (
	"net/http/httptest"
	"pizziorder-go/clientes"
	"pizziorder-go/pedidos"
	"pizziorder-go/productos"
	"strings"
	"testing"
)

func servidorPrueba() *Server {
	cs := clientes.NuevoService()
	ps := productos.NuevoService()
	os := pedidos.NuevoService()
	ps.CargarCatalogoInicial()
	return NuevoServer(cs, ps, os)
}

func TestServiciosWebJSON(t *testing.T) {
	s := servidorPrueba()
	h := s.Handler()
	casos := []struct {
		metodo, ruta, body string
		status             int
	}{
		{"GET", "/api/clientes", "", 200},
		{"POST", "/api/clientes", `{"nombre":"Ana Torres","telefono":"0991234567"}`, 201},
		{"GET", "/api/productos", "", 200},
		{"POST", "/api/productos", `{"nombre":"Pizza API","categoria":"Pizza","precio":9.5}`, 201},
		{"GET", "/api/pedidos", "", 200},
		{"POST", "/api/pedidos", `{"cliente_id":1,"items":[{"producto_id":1,"cantidad":2}]}`, 201},
		{"PUT", "/api/pedidos/1001/estado", `{"estado":"En preparación"}`, 200},
		{"GET", "/api/reportes/resumen", "", 200},
	}
	for i, c := range casos {
		req := httptest.NewRequest(c.metodo, c.ruta, strings.NewReader(c.body))
		if c.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != c.status {
			t.Fatalf("caso %d %s %s: esperado %d, obtuvo %d: %s", i+1, c.metodo, c.ruta, c.status, rr.Code, rr.Body.String())
		}
		if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("caso %d no devolvió JSON", i+1)
		}
	}
}
