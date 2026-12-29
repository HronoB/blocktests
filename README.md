

# experimental blockchain network written in Go.
Blockchain test project with POW

### example requests:
```sh
curl http://127.0.0.1:8080/info/mainchain
curl http://127.0.0.1:8080/info/systeminfo
curl http://127.0.0.1:8080/info/otherhosts
```

## How it works

- Peer discovery — Nodes exchange host lists and request the main chain from peers over HTTP.
- Transaction processing — Nodes check signatures and balances, reject duplicate transactions, and prepare transactions for mining.
- Proof of work — Miners search for a nonce that satisfies the block difficulty. Nodes switch to a competing branch when its accumulated work exceeds that of the current branch.
- State management — A persistent hash map tracks account balances, and a treap indexes applied transactions for duplicate detection.

