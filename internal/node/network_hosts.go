package node

import (
	"blocktests/internal/chain"
	"blocktests/internal/collections"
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

	Key   collections.PublicKey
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

func (sess *Session) UpdateAvailiableHosts(from *Host) {
	client := http.Client{Timeout: 200 * time.Millisecond}
	req, errRec := client.Get(from.GetHttp("info/otherhosts"))
	if errRec != nil {
		return
	}
	var otherHosts []Host
	errDec := json.NewDecoder(req.Body).Decode(&otherHosts)
	if errDec != nil {
		return
	}

	for _, val := range otherHosts {
		sess.SuggestHost(val.Ipaddress, val.Port)
	}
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

		sess.UpdateAvailiableHosts(&hostData)

		break
	}

}

func (sess *Session) ResendBlock(block *chain.ExtendedBlock) {
	hosts := sess.GetConfirmedHostsList()
	for _, host := range hosts {
		sess.lightweightTasks.Go(func() {
			client := http.Client{Timeout: 400 * time.Millisecond}
			body, _ := json.Marshal(block)
			_, err := client.Post(host.GetHttp("inbound/spreadblock"),
				"application/json", bytes.NewReader(body))
			if err != nil {
				return
			}
		})
	}

}
