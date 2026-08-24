package utilidades

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var lector = bufio.NewReader(os.Stdin)

func LeerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

func LeerEntero(mensaje string) (int, error) {
	texto := LeerTexto(mensaje)
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, errors.New("debe ingresar un número entero válido")
	}
	return n, nil
}

func LeerDecimal(mensaje string) (float64, error) {
	texto := strings.ReplaceAll(LeerTexto(mensaje), ",", ".")
	n, err := strconv.ParseFloat(texto, 64)
	if err != nil {
		return 0, errors.New("debe ingresar un valor numérico válido")
	}
	return n, nil
}

func Pausa() {
	_ = LeerTexto("\nPresione ENTER para continuar...")
}
