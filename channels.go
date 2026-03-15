package main

import (
	"fmt"
	"sync"
	"time"
)

func sendMessage(num int, msgChan chan<- string, wg *sync.WaitGroup) {
	fmt.Printf("Sending Message %d\n", num)
	
	time.Sleep(time.Second * time.Duration(num))
	
	msg := fmt.Sprintf("Message %d Sent!", num)
	
	msgChan <- msg
	
	wg.Done()
}

func receiveMessages(msgs <-chan string) {
	fmt.Println("Waiting for Messages")
	
	for msg := range msgs {
		fmt.Println("Received: ", msg)
	}
}

func channelling() {
	msgChan := make(chan string)
	
	wg := sync.WaitGroup{}
	
	wg.Add(2)
	
	go sendMessage(2, msgChan, &wg)
	go sendMessage(3, msgChan, &wg)
	
	// msg1 := <- msgChan
	// fmt.Println(msg1)
	
	// msg2 := <- msgChan
	// fmt.Println(msg2)
	
	go func(){
		receiveMessages(msgChan)
	}()
	
	wg.Wait()
	close(msgChan)
	
	fmt.Println("Work Done")
}