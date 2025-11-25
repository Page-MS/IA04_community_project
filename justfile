alias t := test
alias w := runw

run:
    go run ./cmd/main.go

# run with watcher
runw:
    wgo run ./cmd/main.go

app:
    cd app && pnpm dev

test count="1":
    go test -v ./... -count={{count}}
