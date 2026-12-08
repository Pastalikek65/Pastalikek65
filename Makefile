.PHONY: test vet fmt verify generate generate-offline check clean

test:
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

verify:
	go run ./cmd/profilegen -verify-only -assets assets

generate:
	go run ./cmd/profilegen -user Pastalikek65 -assets assets -readme README.md

generate-offline:
	go run ./cmd/profilegen -input testdata/snapshot.json -assets assets -readme README.md

check:
	go run ./cmd/profilegen -input testdata/snapshot.json -assets assets -readme README.md -check

clean:
	rm -f profilegen profilegen.exe coverage.out
