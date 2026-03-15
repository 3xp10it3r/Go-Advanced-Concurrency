package main

import (
	"fmt"
	"sync"
	"time"
)

type Order struct {
	TableNumber int64
	PrepTime time.Duration
}

func processOrder(waiterID int, order Order) {
	fmt.Printf("Waiter %d is processing order for table %d, will take %v\n", waiterID, order.TableNumber, order.PrepTime);
	
	time.Sleep(order.PrepTime)
	
	fmt.Printf("Waiter %d is done with order for table %d\n", waiterID, order.TableNumber)
}

func main() {
	channelling()
	
	selectChannel()
	
	raceConditions()
	
	workerPools()
	
	orders := []Order {
		{TableNumber: 1, PrepTime: 2 * time.Second},
		{TableNumber: 2, PrepTime: 3 * time.Second},
		{TableNumber: 3, PrepTime: 1 * time.Second},
		{TableNumber: 4, PrepTime: 2 * time.Second},
		{TableNumber: 5, PrepTime: 4 * time.Second},
	}
	
	// for _, order := range orders {
	// 	go processOrder(order) // goroutine to process each order concurrently, lightweight thread
	// }
	
	// time.Sleep(time.Second * 10)
	// fmt.Scanln()
	
	wg := sync.WaitGroup{}
	
	for waiterID, order := range orders {
		// wg.Add(1)
		// go func() {
		// 	defer wg.Done()
		// 	processOrder(waiterID, order)
		// }()
		wg.Go(func() {
			processOrder(waiterID, order)
		})
	}
	
	wg.Wait()
	
	fmt.Println("\nAll orders Done")
}