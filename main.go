package main

import (
	"os"
	"sync"
)

func main() {

	wg := sync.WaitGroup{}

	master1 := NewSession(8080)
	master2 := NewSession(8081)

	controller1 := CreateMaintainedSession(master1, os.Stdin, os.Stdout)

	wg.Go(func() {
		controller1.Run()
	})

	fileIn, err1 := os.Open("commandsInput.txt")
	fileOut, err2 := os.Create("commandsOutput.txt")
	if err1 == nil && err2 == nil {
		controller2 := CreateMaintainedSession(master2, fileIn, fileOut)

		wg.Go(func() {
			controller2.Run()
			fileIn.Close()
			fileOut.Close()
		})
	}

	wg.Wait()

}
