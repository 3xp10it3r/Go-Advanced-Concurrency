package main

import (
	"fmt"
	"sync"
	"time"
)

func waiter(id int, orders <-chan Order, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("Waiter %d, starting work\n", id)
	
	for order := range orders {
		fmt.Printf("Waiter %d is processing order for table %d, will take %v\n", id, order.TableNumber, order.PrepTime);
		
		time.Sleep(order.PrepTime)
		
		fmt.Printf("Waiter %d is done with order for table %d\n", id, order.TableNumber)
	}
	
	fmt.Printf("Waiter %d going home, job's done\n", id)
}

func workerPools() {
	start := time.Now()
	
	orders := []Order{
		{TableNumber: 1, PrepTime: 2 * time.Second},
		{TableNumber: 2, PrepTime: 3 * time.Second},
		{TableNumber: 3, PrepTime: 1 * time.Second},
		{TableNumber: 4, PrepTime: 2 * time.Second},
		{TableNumber: 5, PrepTime: 5 * time.Second},
	}
	
	const numWaiters = 5 // number of workers
	
	jobs := make(chan Order, len(orders))
	
	// start waiters (worker pool)
	
	wg := sync.WaitGroup{}
	
	for i := 1; i <= numWaiters; i++ {
		wg.Add(1)
		go waiter(i, jobs, &wg)
	}
	
	fmt.Println("Adding orders to the queue....")
	
	for _, order := range orders {
		jobs <- order
	}
	
	close(jobs)
	
	wg.Wait()
	
	fmt.Println("All order processed!")
	fmt.Println("Total time taken: ", time.Since(start))
}