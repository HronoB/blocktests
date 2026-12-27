package main

import (
	"fmt"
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

	alive int

	addedHosts     []Host
	confirmedHosts map[string]Host

	blockStorage []ExtendedBlock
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
	result.myself.key = result.myKey.GetPublic()
	result.myself.port = 0
	result.myself.ipaddress = nil

	result.mux = http.NewServeMux()
	result.confirmedHosts = make(map[string]Host, 0)
	result.addedHosts = make([]Host, 0)

	result.blockStorage = make([]ExtendedBlock, 0)
	result.alive = 1

	return &result
}

func (sess *Session) SetHandlers() {
	http.HandleFunc("/handshake", sess.HandshakeHandler)
	http.ListenAndServe(fmt.Sprintf(":%d", sess.myself.port), sess.mux)
}

func (sess *Session) AddHost(addr net.IP, port int) {
	sess.globalMutex.Lock()
	sess.addedHosts = append(sess.addedHosts, Host{ipaddress: addr, port: port})
	sess.globalMutex.Unlock()
}

func (sess *Session) Maintain() int {
	if len(sess.addedHosts) > 0 {
		sess.globalMutex.Lock()
		sess.HandshakeHost(&sess.addedHosts[len(sess.addedHosts)-1])
		sess.addedHosts = sess.addedHosts[:len(sess.addedHosts)-1]
		sess.globalMutex.Unlock()
		return 1
	}
	return 0
}
