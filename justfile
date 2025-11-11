alias t := test

test count="1":
    go test -v ./... -count={{count}}