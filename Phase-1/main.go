package main
import (
	"fmt"
	"sync"
)


func worker(name string, wg *sync.WaitGroup){
	defer wg.Done()
	fmt.Println(name, "started working")
	fmt.Println(name, "finished working")
}

func main(){
	var wg sync.WaitGroup

	workers := []string{"Gorutine1", "Goroutine2", "Gorutine3"}

	for _, w := range workers{
		wg.Add(1)
		go worker(w, &wg)
	}
	wg.Wait() 
}