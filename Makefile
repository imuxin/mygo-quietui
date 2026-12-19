.PHONY: check ci vet

vet:
	@set -eu; \
	if command -v mygo >/dev/null 2>&1; then \
		mygo vet .; \
	elif [ -d ../mygo/cmd/mygo ]; then \
		dir=$$(pwd); (cd ../mygo && go run ./cmd/mygo vet "$$dir"); \
	else \
		go vet -mod=readonly ./...; \
	fi

check ci:
	@set -eu; \
	unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then printf 'Run gofmt on these files:\n%s\n' "$$unformatted"; exit 1; fi
	$(MAKE) vet
	CGO_ENABLED=0 go build -mod=readonly ./...
	CGO_ENABLED=0 go build -mod=readonly -tags mygo_noinspector ./...
	go test -mod=readonly -count=1 -v -race ./...
