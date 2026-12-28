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
	Ipaddress net.IP
	Port      int

	Key   PublicKey
	trust float32
}

func (host *Host) GetAddress() string {
	return fmt.Sprintf("%s:%d", host.Ipaddress, host.Port)
}

func (host *Host) GetHttp(path string) string {
	result := fmt.Sprintf("http://%s/%s", host.GetAddress(), path)
	return result
}

func (sess *Session) HandshakeHandler(w http.ResponseWriter, r *http.Request) {

	var other Host
	err := json.NewDecoder(r.Body).Decode(&other)
	if err != nil {
		return
	}

	sess.ConfirmHost(&other)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sess.myself)
}

func (sess *Session) HandshakeHost(host *Host) {
	for range 5 {
		client := http.Client{Timeout: 200 * time.Millisecond}
		body, _ := json.Marshal(&sess.myself)
		req, errRequest := client.Post(host.GetHttp("handshake"), "application/json",
			bytes.NewReader(body))
		if errRequest != nil {
			continue
		}

		var hostData Host
		_ = json.NewDecoder(req.Body).Decode(&hostData)
		if hostData.GetAddress() != host.GetAddress() {
			return
		}

		sess.ConfirmHost(&hostData)

		req.Body.Close()
		break
	}

}
