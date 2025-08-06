package main

import (
	"fmt"
	"sync"
)

func runTask(taskId int, w *sync.WaitGroup) {
	defer w.Done();
	fmt.Println("Running Task: ", taskId)
}

func main() {
	var wg sync.WaitGroup
	for i:= 0; i <=10; i++ {
		wg.Add(1)
		go runTask(i, &wg);
	}
	wg.Wait()
}