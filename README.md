# holdemeq

[![CI](https://github.com/johannm/holdemeq/actions/workflows/ci.yml/badge.svg)](https://github.com/johannm/holdemeq/actions/workflows/ci.yml)

Heads-up (2-hand) Texas hold'em equity calculator. It runs a Monte Carlo simulation and ranks hands with a lookup-table 5-card evaluator.

Requires Go 1.23 or later.

## Installation

```sh
go install github.com/johannm/holdemeq/cmd/holdemeq@latest
go install github.com/johannm/holdemeq/cmd/holdemeq-server@latest
```

Or build from a clone with `go build ./cmd/...`.

## Command-line usage

Cards are written as rank (`2`–`9`, `T`, `J`, `Q`, `K`, `A`) followed by suit (`c`, `d`, `h`, `s`), with no spaces: `AsKd`.

```sh
holdemeq AsKd QhQc              # preflop
holdemeq AsKd QhQc AhKsTc       # on the flop
holdemeq AsKd QhQc AhKsTcJs     # on the turn
holdemeq -n 100000 AsKd QhQc    # fewer simulated deals (default 1,000,000)
```

Output:

```
n: 1000000, win: 0.4275, lose: 0.5691, draw: 0.0034
equity: 0.4292
```

## HTTP server

```sh
holdemeq-server -addr :8080 -n 100000
```

`POST /equity` with a JSON body. `Board` is optional.

```sh
curl -X POST localhost:8080/equity -d '{"Hand1":"AsKd","Hand2":"QhQc","Board":"AhKsTc"}'
```

```json
{"Hand1":"AsKd","Hand2":"QhQc","Board":"AhKsTc","N":100000,"Win":...,"Lose":...,"Draw":...,"Equity":...}
```

Invalid cards, a wrong number of cards, or a card used twice return `400` with a plain-text message.

## Development

```sh
go vet ./...
go test -race ./...
```
