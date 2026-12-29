package node

import (
	"blocktests/internal/chain"
	"net"
)

func (sess *Session) SuggestHost(addr net.IP, port int) {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()
	toAdd := Host{Ipaddress: addr, Port: port}
	if _, exists := sess.confirmedHosts[toAdd.GetAddress()]; exists {
		return
	}
	sess.addedHosts = append(sess.addedHosts, toAdd)
}

func (sess *Session) ConfirmHost(other *Host) {
	sess.globalMutex.Lock()
	sess.confirmedHosts[other.GetAddress()] = *other
	sess.globalMutex.Unlock()
}

func (sess *Session) GetConfirmedHostsList() []Host {
	sess.globalMutex.Lock()
	hosts := make([]Host, len(sess.confirmedHosts))
	counter := 0
	for _, v := range sess.confirmedHosts {
		hosts[counter] = v
		counter++
	}
	sess.globalMutex.Unlock()
	return hosts
}

func (sess *Session) SuggestBlock(block *chain.HashBlock) {
	sess.globalMutex.Lock()
	sess.blocksIncoming.Insert(block)
	sess.globalMutex.Unlock()
}

func (sess *Session) Stop() {
	sess.globalMutex.Lock()
	sess.logReader.Close()
	sess.logger.Close()
	sess.alive.Store(0)
	sess.globalMutex.Unlock()
}

func (sess *Session) Maintain() int {
	sess.globalMutex.Lock()
	if len(sess.addedHosts) > 0 {
		toHandshake := &sess.addedHosts[len(sess.addedHosts)-1]
		sess.addedHosts = sess.addedHosts[:len(sess.addedHosts)-1]
		sess.globalMutex.Unlock()

		if toHandshake.GetAddress() != sess.myself.GetAddress() {
			sess.HandshakeHost(toHandshake)
		}
		return 1
	}
	if !sess.blocksIncoming.Empty() {
		toTest := *sess.blocksIncoming.Begin()
		sess.blocksIncoming.Remove(toTest)
		_, alreadyAdded := sess.blockStorage[toTest.CurrHash]
		sess.globalMutex.Unlock()
		if !alreadyAdded {
			if candidateForMain := sess.ValidateBlock(*toTest); candidateForMain != nil {
				sess.lightweightTasks.Go(func() {
					sess.ResendBlock(candidateForMain)
				})
				sess.ConsiderAsNewMain(candidateForMain)
			}
		}
		return 1
	}
	if sess.currentlyMining == nil {
		sess.globalMutex.Unlock()

		sess.PrepareTransactions()

		return 1
	}
	if len(sess.blocksHanging) > 5 {
		sess.globalMutex.Unlock()
		sess.RepairHangingBlocks()
		return 1
	}
	sess.globalMutex.Unlock()
	return 0
}

func (sess *Session) GetCurrentBranch() chain.ExtendedBlock {
	defer sess.branchMutex.Unlock()
	sess.branchMutex.Lock()
	return sess.currentBranch
}

func (sess *Session) AppendTransaction(trx *chain.Transaction) {
	sess.globalMutex.Lock()
	sess.transactionsBuffer.PushFront(*trx)
	sess.globalMutex.Unlock()
}
