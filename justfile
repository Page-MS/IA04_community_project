alias t := test

run:
    go run ./cmd/main.go

test count="1":
    go test -v ./... -count={{count}}
