package main

import (
	"fmt"
	"sync"
	"time"
)

// the main go routine adds two items to a queue and then waits until a signal is recieved (upon receiving which it attempts to add new items to the queue)
func main() {
	c := sync.NewCond(&sync.Mutex{})
	queue := make([]interface{}, 0, 10)
	removeFromQueue := func(wg *sync.WaitGroup, delay time.Duration) {
		defer wg.Done()
		time.Sleep(delay)
		c.L.Lock()
		queue = queue[1:]
		fmt.Println("Removed from queue")
		c.L.Unlock()
		c.Signal()
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		c.L.Lock()
		for len(queue) == 2 {
			c.Wait()
		}
		fmt.Println("Adding to queue", i)
		queue = append(queue, struct{}{})
		go removeFromQueue(&wg, 1*time.Second)
		c.L.Unlock()
	}
	wg.Wait()
}
