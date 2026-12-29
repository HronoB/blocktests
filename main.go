package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/big"
	"math/rand/v2"
	"os"
	"strconv"
	"sync"
	"time"
)

type NullWriter struct{}

func (w NullWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

func BenchmarkKeys() {
	pcg := rand.NewPCG(uint64(time.Now().Nanosecond()), uint64(time.Now().Nanosecond()))
	rng := rand.New(pcg)
	tests := 5

	prKeys := make([]PrivateKey, tests)
	pbKeys := make([]PublicKey, tests)
	signs := make([]*big.Int, tests)
	buffer := big.NewInt(0)

	fmt.Println("started")
	for i := range tests {
		prKeys[i] = GeneratePrivate(rng, 256)
	}
	fmt.Println("generated private")
	for i := range tests {
		pbKeys[i] = prKeys[i].GetPublic()
	}
	fmt.Println("generated public")
	for i := range tests {
		message := "message"
		hsh := sha256.Sum256([]byte(message))
		signs[i] = prKeys[i].Sign(buffer.SetBytes(hsh[:]))
	}
	fmt.Println("signed messages")

}

func main() {

	BenchmarkKeys()

	wg := sync.WaitGroup{}

	parall := 5
	controllers := make([]SessionController, parall)
	for i := range parall {
		controllers[i].session = NewSession(8082 + i)
	}

	master1 := NewSession(8080)
	master2 := NewSession(8081)

	for i := range parall {
		command := "echo " + strconv.Itoa(i) + "\n" +
			"add-host 127.0.0.1 8080" + "\n"
		reader := bytes.NewReader([]byte(command))

		controllers[i] =
			CreateMaintainedSession(controllers[i].session, reader, NullWriter{})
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
