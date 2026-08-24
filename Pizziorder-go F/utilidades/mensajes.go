package utilidades

import "fmt"

func Banner() {
	fmt.Println("\n╔════════════════════════════════════════════╗")
	fmt.Println("║              PIZZIORDER PRO                ║")
	fmt.Println("║       Sistema de Gestión de Pedidos        ║")
	fmt.Println("╚════════════════════════════════════════════╝")
}

func Exito(mensaje string) { fmt.Println("✓", mensaje) }
func Error(err error)      { fmt.Println("✗ Error:", err) }
func Info(mensaje string)  { fmt.Println("ℹ", mensaje) }
