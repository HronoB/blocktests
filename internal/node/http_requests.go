package node

import (
	"blocktests/internal/chain"
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"slices"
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

func (sess *Session) RepairHangingBlocks() {
	sess.globalMutex.Lock()
	hanging := slices.Clone(sess.blocksHanging)
	sess.globalMutex.Unlock()
	justified := make(map[[32]byte]*chain.HashBlock)
	hosts := sess.GetConfirmedHostsList()

	gossipSize := min(len(hosts), max(4, len(hosts)/5))
	quorumSize := (gossipSize + 1) / 2

	localRandom := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano())))

	for depth := 5; len(hanging) > 0; depth *= 2 {
		allPools := make([][]chain.HashBlock, len(hosts))
		toAsk := make([][][32]byte, len(hosts))
		for _, elem := range hanging {
			for range gossipSize {
				hostIx := localRandom.IntN(len(hosts))
				toAsk[hostIx] = append(toAsk[hostIx], elem.CurrHash)
			}
		}
		var wg sync.WaitGroup
		for hostIx := range allPools {
			wg.Go(func() {
				allPools[hostIx] = make([]chain.HashBlock, 0)
				client := http.Client{Timeout: 100 * time.Millisecond}
				var request JsonMainChainRequest
				for reqIx := range len(toAsk[hostIx]) {
					request.Anchor = toAsk[hostIx][reqIx]
					request.Delta = int64(-depth)
					body, _ := json.Marshal(&request)
					resp, errResp := client.Post(hosts[hostIx].GetHttp("info/mainchain"),
						"application/json", bytes.NewReader(body))
					if errResp != nil {
						continue
					}
					var resultingExtBlock []chain.ExtendedBlock
					err := json.NewDecoder(resp.Body).Decode(&resultingExtBlock)
					for _, elem := range resultingExtBlock {
						allPools[hostIx] = append(allPools[hostIx], elem.HashBlock)
					}
					if err != nil {
						return
					}
				}
			})
		}
		wg.Wait()
		trustLevels := make(map[[32]byte]int)
		for i := range allPools {
			for j := range allPools[i] {
				trustLevels[allPools[i][j].CurrHash] += 1
			}
		}
		currentlyChecking := make(map[[32]byte]*chain.HashBlock, 0)
		for i := range allPools {
			for j := range allPools[i] {
				if trustLevels[allPools[i][j].CurrHash] < quorumSize {
					continue
				}
				currentlyChecking[allPools[i][j].CurrHash] = &allPools[i][j]
				trustLevels[allPools[i][j].CurrHash] = 0
			}
		}
		hanging = make([]chain.HashBlock, 0)
		for _, vu := range currentlyChecking {
			justice := false
			if _, ok1 := currentlyChecking[vu.PrevHash]; ok1 {
				justice = true
			} else if _, ok2 := justified[vu.PrevHash]; ok2 {
				justice = true
			}
			if justice {
				justified[vu.CurrHash] = vu
			} else {
				hanging = append(hanging, *vu)
			}
		}
		sess.globalMutex.Lock()
		for ix := range hanging {
			if _, ok := sess.blockStorage[hanging[ix].CurrHash]; ok {
				justified[hanging[ix].CurrHash] = &hanging[ix]
				hanging[ix], hanging[len(hanging)-1] = hanging[len(hanging)-1], hanging[ix]
				hanging = hanging[:len(hanging)-1]
			}
		}
		sess.globalMutex.Unlock()
	}

	sess.globalMutex.Lock()
	graphStatus := make(map[[32]byte]int)
	for _, vu := range justified {
		blockPtr := vu
		var locatedParent *[32]byte = nil
		for {
			if graphStatus[blockPtr.CurrHash] == 1 {
				locatedParent = &blockPtr.CurrHash
				break
			}
			if graphStatus[blockPtr.CurrHash] == 2 {
				locatedParent = nil
				break
			}
			if _, ok := sess.blockStorage[blockPtr.PrevHash]; ok {
				locatedParent = &blockPtr.CurrHash
				break
			}
			prevJust, ok := justified[blockPtr.PrevHash]
			if !ok {
				break
			}
			blockPtr = prevJust
		}
		blockPtr = vu
		for {
			if locatedParent == nil {
				graphStatus[blockPtr.CurrHash] = 2
			} else {
				graphStatus[blockPtr.CurrHash] = 1
			}
			prevJust, ok := justified[blockPtr.PrevHash]
			if !ok || prevJust.IsGenesis() {
				break
			}
			blockPtr = prevJust
		}
	}
	for _, vu := range justified {
		if graphStatus[vu.CurrHash] == 1 {
			sess.blocksIncoming.Insert(vu)
		}
	}
	for _, elem := range sess.blocksHanging {
		sess.blocksIncoming.Insert(&elem)
	}
	clear(sess.blocksHanging)
	sess.blocksHanging = sess.blocksHanging[:0]
	sess.globalMutex.Unlock()
}

func (sess *Session) ResendBlock(block *chain.ExtendedBlock) {
	// (late) todo: gossip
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
