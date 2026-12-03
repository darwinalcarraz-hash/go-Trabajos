package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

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
	fmt.Print("Ingresa los números separados por espacios: ")
	linea, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	var nums []int
	for _, p := range strings.Fields(linea) {
		if n, err := strconv.Atoi(p); err == nil {
			nums = append(nums, n)
		}
	}
	if len(nums) == 0 {
		fmt.Println("No ingresaste números válidos.")
		return
	}

	cMax, cProd, cPares := make(chan int), make(chan int), make(chan int)

	go maximo(nums, cMax)
	go producto(nums, cProd)
	go pares(nums, cPares)

	fmt.Println("Máximo:", <-cMax)
	fmt.Println("Producto:", <-cProd)
	fmt.Println("Pares:", <-cPares)
}