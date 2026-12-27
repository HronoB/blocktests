package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"sync"
	"time"
)

type Session struct {
	myself Host
	myKey  PrivateKey

	globalMutex sync.Mutex
	mux         *http.ServeMux

	alive     int
	logger    io.Writer
	logReader io.Reader

	addedHosts     []Host
	confirmedHosts map[string]Host

	blockStorage       []ExtendedBlock
	transactionsBuffer Queue[Transaction]
}

func (sess *Session) Stop() {
	sess.globalMutex.Lock()
	sess.alive = 0
	sess.globalMutex.Unlock()
}

func NewSession(port int) *Session {
	var result Session
	result.myKey = GeneratePrivate(rand.New(rand.NewPCG(
		uint64(time.Now().Nanosecond()), 12314)), 256)
	result.myself.Key = result.myKey.GetPublic()
	result.myself.Port = port
	result.myself.Ipaddress = net.ParseIP("127.0.0.1")

	result.mux = http.NewServeMux()
	result.confirmedHosts = make(map[string]Host, 0)
	result.addedHosts = make([]Host, 0)

	result.blockStorage = make([]ExtendedBlock, 0)
	result.alive = 1

	result.logReader, result.logger = io.Pipe()

	result.SetHandlers()

	return &result
}

func (sess *Session) SetHandlers() {
	sess.mux.HandleFunc("/handshake", sess.HandshakeHandler)
	go func() {
		http.ListenAndServe(fmt.Sprintf(":%d", sess.myself.Port), sess.mux)
	}()
}

func (sess *Session) SuggestHost(addr net.IP, port int) {
	sess.globalMutex.Lock()
	sess.addedHosts = append(sess.addedHosts, Host{Ipaddress: addr, Port: port})
	sess.globalMutex.Unlock()
}

func (sess *Session) ConfirmHost(other *Host) {
	sess.globalMutex.Lock()
	sess.confirmedHosts[other.GetAddress()] = *other
	fmt.Fprintf(sess.logger, "DEBUG added host %s\n", other.GetAddress())
	sess.globalMutex.Unlock()

}

func (sess *Session) Maintain() int {
	if len(sess.addedHosts) > 0 {
		sess.HandshakeHost(&sess.addedHosts[len(sess.addedHosts)-1])
		sess.globalMutex.Lock()
		sess.addedHosts = sess.addedHosts[:len(sess.addedHosts)-1]
		sess.globalMutex.Unlock()
		return 1
	}
	return 0
}
