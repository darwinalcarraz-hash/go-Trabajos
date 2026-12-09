package main

import "fmt"

func maximo(nums []int, c chan<- int) {
	max := nums[0]
	for _, n := range nums {
		if n > max {
			max = n
		}
	}
	c <- max
}

func producto(nums []int, c chan<- int) {
	p := 1
	for _, n := range nums {
		p *= n
	}
	c <- p
}

func pares(nums []int, c chan<- int) {
	total := 0
	for _, n := range nums {
		if n%2 == 0 {
			total++
		}
	}
	c <- total
}

func main() {
	var cantidad int
	fmt.Print("¿Cuántos números vas a ingresar? ")
	fmt.Scan(&cantidad)

	if cantidad <= 0 {
		fmt.Println("Debes ingresar al menos un número.")
		return
	}

	nums := make([]int, cantidad)
	for i := 0; i < cantidad; i++ {
		fmt.Print("Número ", i+1, ": ")
		fmt.Scan(&nums[i])
	}

	cMax, cProd, cPares := make(chan int), make(chan int), make(chan int)

	go maximo(nums, cMax)
	go producto(nums, cProd)
	go pares(nums, cPares)

	fmt.Println("Máximo:", <-cMax)
	fmt.Println("Producto:", <-cProd)
	fmt.Println("Pares:", <-cPares)
}