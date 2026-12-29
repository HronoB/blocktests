package node

import (
	"blocktests/internal/chain"
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type SessionController struct {
	session *Session

	input  io.Reader
	output io.Writer
}

func (master *SessionController) AttachSession(port int, input io.Reader, output io.Writer) {
	master.session = NewSession(port)
	master.input = input
	master.output = output
}

func (master *SessionController) IsRunning() bool {
	return master.session.alive.Load() != 0
}

func (master *SessionController) HandleCommand(comm string) int {

	//fmt.Printf("Mux %s: %s\n", master.session.myself.GetAddress(), comm)

	arguments := make([]string, 0)
	arguments = strings.Split(comm, " ")
	if len(arguments) == 0 {
		return -1
	}

	name := arguments[0]

	switch name {
	case "exit":
		master.session.Stop()
		break
	case "echo":
		for i := 0; i < len(arguments); i++ {
			fmt.Fprintf(master.output, "%s ", arguments[i])
		}
		fmt.Fprintln(master.output)
		break
	case "add-host":
		if len(arguments) < 3 {
			return -1
		}
		ip := net.ParseIP(arguments[1])
		port, _ := strconv.Atoi(arguments[2])
		master.session.SuggestHost(ip, port)
	case "wait":
		if len(arguments) < 2 {
			return -1
		}
		duration, _ := strconv.Atoi(arguments[1])
		time.Sleep(time.Duration(duration) * time.Millisecond)
	default:
		fmt.Fprintf(master.output, "Unknown command: %s\n", name)
	}

	return 0

}

func (master *SessionController) HandleRequests() {

}

func (master *SessionController) MineBlocks() {
	pcg := rand.NewPCG(uint64(time.Now().Nanosecond()), uint64(time.Now().Nanosecond()))
	rng := rand.New(pcg)
	for master.IsRunning() {

		time.Sleep(500 * time.Millisecond)

		master.session.globalMutex.Lock()
		toMine := master.session.currentlyMining
		master.session.globalMutex.Unlock()

		if toMine == nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		prepared := toMine.ToHashBlock()
		found := chain.FindNonce(&prepared, 100_000, rng)

		if found == 0 {
			continue
		}

		master.session.branchMutex.Lock()
		if master.session.currentBranch.CurrHash != prepared.PrevHash {
			master.session.branchMutex.Unlock()
			continue
		}

		master.session.globalMutex.Lock()

		ext := master.session.AddPreValidatedBlock(&prepared)
		ext.Status = chain.Valid
		master.session.globalMutex.Unlock()

		master.session.PropagateOwnBlock(ext)

		master.session.globalMutex.Lock()
		ValidateThenApplyBlock(&master.session.currentBalances,
			&master.session.transactionsApplied, ext)
		master.session.currentBranch = *ext
		master.session.currentlyMining = nil
		master.session.globalMutex.Unlock()

		master.session.branchMutex.Unlock()

	}
}

func (master *SessionController) MaintainSession() {
	for master.IsRunning() {
		productive := master.session.Maintain()
		if productive == 0 {
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func (master *SessionController) UserCode() {
	for master.IsRunning() {
		time.Sleep(5 * time.Second)
		fmt.Fprintf(master.session.logger, "Block count: %d\n",
			master.session.GetCurrentBranch().BlockNumber)
	}
}

func (master *SessionController) Run() {

	wg := sync.WaitGroup{}

	wg.Go(func() {
		master.HandleRequests()
	})

	wg.Go(func() {
		master.MineBlocks()
	})

	wg.Go(func() {
		master.MaintainSession()
	})

	wg.Go(func() {
		for master.IsRunning() {
			io.Copy(master.output, master.session.logReader)
		}
	})

	//refresh Hhsts
	wg.Go(func() {
		rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano())))
		for master.IsRunning() {
			time.Sleep(2000 * time.Millisecond)
			availiableHosts := master.session.GetConfirmedHostsList()
			if len(availiableHosts) == 0 {
				continue
			}
			master.session.UpdateAvailiableHosts(&availiableHosts[rng.IntN(len(availiableHosts))])
		}
	})

	wg.Go(func() {
		master.UserCode()
	})

	wg.Go(func() {
		scanner := bufio.NewScanner(master.input)
		for master.IsRunning() {
			scanRes := scanner.Scan()
			if !scanRes {
				break
			}
			str := scanner.Text()
			master.HandleCommand(str)
		}
	})

	wg.Wait()
}
