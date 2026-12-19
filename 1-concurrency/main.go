package main

import (
	"fmt"
	"math/rand"
)

func main() {
	arr := []int{}
	ch1 := make(chan int)
	ch2 := make(chan int)
	for range 10 {
		arr = append(arr, rand.Intn(101))
	}

	go func() {
		for _, i := range arr {
			ch1 <- i
		}
		close(ch1)
	}()

	go func() {
		for val := range ch1 {
			ch2 <- val * val
		}
		close(ch2)
	}()

	for val := range ch2 {
		fmt.Println(val)
	}

}
