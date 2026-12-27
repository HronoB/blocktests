package main

import (
	"math/rand/v2"
	"net"
	"sync"
	"time"
)

type Host struct {
	address net.IP
	port    int

	key   PublicKey
	trust float32
}
type Session struct {
	myKey       PrivateKey
	globalMutex sync.Mutex

	alive int

	addedHosts     []Host
	confirmedHosts []Host

	blockStorage []ExtendedBlock
}

func (sess *Session) Stop() {
	sess.globalMutex.Lock()
	sess.alive = 0
	sess.globalMutex.Unlock()
}

func NewSession() *Session {
	var result Session
	result.myKey = GeneratePrivate(rand.New(rand.NewPCG(
		uint64(time.Now().Nanosecond()), 12314)), 256)
	result.confirmedHosts = make([]Host, 0)
	result.addedHosts = make([]Host, 0)
	result.blockStorage = make([]ExtendedBlock, 0)
	result.alive = 1

	return &result
}

func (sess *Session) AddHost(addr net.IP, port int) {
	sess.globalMutex.Lock()
	sess.addedHosts = append(sess.addedHosts, Host{address: addr, port: port})
	sess.globalMutex.Unlock()
}

func (sess *Session) Maintain() int {
	return 0
}
