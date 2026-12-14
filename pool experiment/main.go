package main

import(
	"sync"
	"fmt"
	
)

func main(){
	var wg sync.WaitGroup

	for i:=0; i<10; i++{
		wg.Add(1)
		go slowGood(i, &wg)
	}
	wg.wait()

	Bad, err:= slowBad()
	if err != nil{
		fmt.Println(err)
	}
	fmt.Println(Bad)
}