GO ?= go
BIN := loc

.DEFAULT_GOAL := help
.PHONY: help check fmt compile vet test run build install uninstall screenshots clean

help:
	@printf "Targets:\n"
	@printf "  check      Format check, compile, vet, and run tests\n"
	@printf "  run        Run on ARGS (default: this folder), e.g. make run ARGS=junegunn/fzf\n"
	@printf "  build      Build ./$(BIN)\n"
	@printf "  install    Install $(BIN) into \$$(go env GOBIN)\n"
	@printf "  uninstall  Remove the installed $(BIN)\n"
	@printf "  screenshots  Regenerate docs/*.png with tmux and freeze (run install first)\n"
	@printf "  clean      Remove build output\n"

fmt:
	@unformatted=$$(gofmt -l .); if [ -n "$$unformatted" ]; then printf "%s\n" "$$unformatted"; exit 1; fi

compile:
	$(GO) build -o /dev/null .

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

check: fmt compile vet test

run:
	$(GO) run . $(ARGS)

build:
	$(GO) build -trimpath -ldflags="-s -w" -o $(BIN) .

install:
	$(GO) install -trimpath -ldflags="-s -w" .

uninstall:
	rm -f "$$($(GO) env GOBIN)/$(BIN)" "$$($(GO) env GOPATH)/bin/$(BIN)"

screenshots:
	./docs/screenshots.sh

clean:
	rm -f $(BIN)
