package main

import (
	"blocktests/internal/collections"
	"blocktests/internal/node"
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

	prKeys := make([]collections.PrivateKey, tests)
	pbKeys := make([]collections.PublicKey, tests)
	signs := make([]*big.Int, tests)
	buffer := big.NewInt(0)

	fmt.Println("started")
	for i := range tests {
		prKeys[i] = collections.GeneratePrivate(rng, 256)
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

type IntComp int

func (self IntComp) Compare(other IntComp) int {
	if self == other {
		return 0
	}
	if self > other {
		return 1
	}
	return -1
}
func BenchmarkTreap() {

	pcg := rand.NewPCG(uint64(time.Now().Nanosecond()), uint64(time.Now().Nanosecond()))
	rng := rand.New(pcg)
	tests := 10

	treap := collections.NewTreap[IntComp]()
	for range tests {
		nxt := IntComp(rng.Int())
		fmt.Print(nxt)
		treap.Insert(nxt)
		fmt.Print(" ", *treap.Find(nxt), "\n")
	}
	sorts := treap.ToSlice()
	for _, elm := range sorts {
		fmt.Print(elm, " ")
	}
	fmt.Println()

}

func main() {

	BenchmarkTreap()
	BenchmarkKeys()

	wg := sync.WaitGroup{}

	parall := 10
	controllers := make([]node.SessionController, parall)

	for i := range parall {
		command := "echo " + strconv.Itoa(i) + "\n" +
			"wait " + strconv.Itoa(i*2000) + "\n" +
			"add-host 127.0.0.1 8080" + "\n"
		reader := bytes.NewReader([]byte(command))

		controllers[i].AttachSession(8082+i, reader, NullWriter{})
	}

	var controller1 node.SessionController
	controller1.AttachSession(8080, os.Stdin, os.Stdout)

	wg.Go(func() {
		controller1.Run()
	})

	fileIn, err1 := os.Open("commandsInput.txt")
	fileOut, err2 := os.Create("commandsOutput.txt")
	if err1 == nil && err2 == nil {
		var master2 node.SessionController
		master2.AttachSession(8081, fileIn, fileOut)

		wg.Go(func() {
			master2.Run()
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
