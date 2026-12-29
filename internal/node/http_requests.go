package node

import (
	"blocktests/internal/chain"
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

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

func (sess *Session) PropagateOwnBlock(ext *chain.ExtendedBlock) {
	sess.globalMutex.Lock()

	wg := sync.WaitGroup{}
	handshakeMutex := sync.Mutex{}

	for _, host := range sess.confirmedHosts {
		wg.Go(func() {
			client := http.Client{Timeout: 200 * time.Millisecond}
			body, _ := json.Marshal(ext.HashBlock)
			for range 3 {

				_, err := client.Post(host.GetHttp("inbound/spreadblock"),
					"application/json", bytes.NewReader(body))
				if err == nil {
					break
				}

				handshakeMutex.Lock()
				sess.HandshakeHost(&host)
				handshakeMutex.Unlock()
			}
		})
	}

	sess.globalMutex.Unlock()
	wg.Wait()
}
