package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func maximo(numeros []int, canal chan int) {
	max := numeros[0]
	for _, n := range numeros {
		if n > max {
			max = n
		}
	}
	canal <- max
}

func producto(numeros []int, canal chan int) {
	resultado := 1
	for _, n := range numeros {
		resultado *= n
	}
	canal <- resultado
}

func contarPares(numeros []int, canal chan int) {
	pares := 0
	for _, n := range numeros {
		if n%2 == 0 {
			pares++
		}
	}
	canal <- pares
}

func leerNumeros() []int {
	lector := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Ingresa los números separados por espacios: ")
		linea, _ := lector.ReadString('\n')
		partes := strings.Fields(linea)

		var numeros []int
		valido := true
		for _, p := range partes {
			n, err := strconv.Atoi(p)
			if err != nil {
				fmt.Printf("\"%s\" no es un número entero. Inténtalo de nuevo.\n", p)
				valido = false
				break
			}
			numeros = append(numeros, n)
		}

		if valido && len(numeros) > 0 {
			return numeros
		}
		if valido {
			fmt.Println("La lista está vacía. Inténtalo de nuevo.")
		}
	}
}

func main() {
	numeros := leerNumeros()

	canalMaximo := make(chan int)
	canalProducto := make(chan int)
	canalPares := make(chan int)

	go maximo(numeros, canalMaximo)
	go producto(numeros, canalProducto)
	go contarPares(numeros, canalPares)

	resultadoMaximo := <-canalMaximo
	resultadoProducto := <-canalProducto
	resultadoPares := <-canalPares

	fmt.Println("\n--- Resultados ---")
	fmt.Println("Lista ingresada:", numeros)
	fmt.Println("Máximo:", resultadoMaximo)
	fmt.Println("Producto:", resultadoProducto)
	fmt.Println("Cantidad de pares:", resultadoPares)
}
