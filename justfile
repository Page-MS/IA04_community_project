alias t := test

run:
    go run ./cmd/main.go

app:
    cd app && pnpm dev

test count="1":
    go test -v ./... -count={{count}}
