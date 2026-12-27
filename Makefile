GO ?= go
STEPS := $(patsubst %/,%,$(sort $(dir $(wildcard [0-9][0-9]-*/main.go))))

.DEFAULT_GOAL := all
.PHONY: all build test vet fmt list verify clean help

all: build verify

build:
	$(GO) build ./...

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

list:
	@printf '%s\n' $(STEPS)

verify: $(addprefix check-,$(STEPS))

clean:
	rm -f coverage.out
	$(GO) clean ./...

help:
	@echo "Targets:"
	@echo "  make                 build all packages and verify every step's output"
	@echo "  make build           go build ./..."
	@echo "  make test            go test ./..."
	@echo "  make vet             go vet ./..."
	@echo "  make fmt             gofmt -w ./..."
	@echo "  make list            list all tutorial steps"
	@echo "  make run-<step>      run one step, e.g. make run-01-hello"
	@echo "  make check-<step>    compare one step's output to its output.txt"
	@echo "  make verify          check every step's output"
	@echo "  make clean           remove coverage.out and build cache entries"

# Explicit phony rules per step (works across GNU Make versions).
define step_rules
.PHONY: run-$(1) check-$(1)
run-$(1):
	$(GO) run ./$(1)
check-$(1):
	$(GO) run ./$(1) | diff -u $(1)/output.txt -
endef

$(foreach step,$(STEPS),$(eval $(call step_rules,$(step))))
