package main

import (
	"bytes"
	"os"
	"strconv"
	"sync"
)

type NullWriter struct{}

func (w NullWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

func main() {

	wg := sync.WaitGroup{}

	parall := 5
	sessions := make([]Session, parall)
	for i := range parall {
		sessions[i] = *NewSession(8082 + i)
	}

	master1 := NewSession(8080)
	master2 := NewSession(8081)

	controllers := make([]SessionController, parall)
	for i := range parall {
		command := "echo " + strconv.Itoa(i) + "\n" +
			"add-host 127.0.0.1 8080" + "\n"
		reader := bytes.NewReader([]byte(command))

		controllers[i] = CreateMaintainedSession(&sessions[i], reader, NullWriter{})
	}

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

	for i := range parall {
		wg.Go(func() {
			controllers[i].Run()
		})
	}

	wg.Wait()

}
