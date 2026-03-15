package main

import (
	"fmt"
	"sync"
)

type database struct {
	users map[int]string
	sync.RWMutex
}

func (db *database) add(i int) {
	db.Lock()
	defer db.Unlock()
	db.users[i] = fmt.Sprintf("user-%d\n", i)
}

func raceConditions() {
	db := &database{
		users: make(map[int]string),
	}
	
	wg := sync.WaitGroup{}
	wg.Add(1)
	
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			db.add(i)
		}
	}()
	
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			db.add(i)
		}
	}()
	
	wg.Wait()
	fmt.Println(db.users)
}