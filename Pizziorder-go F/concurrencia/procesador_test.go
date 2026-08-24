package concurrencia

import "testing"

func TestProcesarPedido(t *testing.T) {
	resultados := ProcesarPedido(1001)
	if len(resultados) != 3 {
		t.Fatalf("se esperaban 3 resultados concurrentes, se obtuvieron %d", len(resultados))
	}
	for _, r := range resultados {
		if r.Mensaje == "" {
			t.Fatal("resultado sin mensaje")
		}
	}
}
