package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

type Host struct {
	ipaddress net.IP
	port      int

	key   PublicKey
	trust float32
}

func (host *Host) GetAddress() string {
	return fmt.Sprintf("%s:%d", host.ipaddress, host.port)
}

func (host *Host) GetUrl(path string) string {
	result := fmt.Sprintf("http://%s/%s:%d", host.ipaddress.String(), path, host.port)
	return result
}

func (sess *Session) HandshakeHandler(w http.ResponseWriter, r *http.Request) {

	var other Host
	err := json.NewDecoder(r.Body).Decode(&other)
	if err != nil {
		return
	}

	sess.globalMutex.Lock()
	sess.confirmedHosts[other.GetAddress()] = other
	sess.globalMutex.Unlock()
	fmt.Println("DEBUG Http INPUT handshake handled")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sess.myself)
}

func (sess *Session) HandshakeHost(host *Host) {
	for range 5 {
		client := http.Client{Timeout: 200 * time.Millisecond}
		body, _ := json.Marshal(sess.myself)
		req, errRequest := client.Post(host.GetUrl("handshake"), "application/json",
			bytes.NewReader(body))
		if errRequest != nil {
			continue
		}
		fmt.Println("DEBUG Http OUTPUT handshake handled")
		var hostData Host
		_ = json.NewDecoder(req.Body).Decode(&hostData)
		if hostData.GetAddress() != host.GetAddress() {
			return
		}
		sess.globalMutex.Lock()
		sess.confirmedHosts[hostData.GetAddress()] = hostData
		sess.globalMutex.Unlock()
		req.Body.Close()
		break
	}

}
