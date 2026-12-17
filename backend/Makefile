GO ?= /usr/local/go/bin/go
SERVICES = bank account stock economy

.PHONY: test build clean

test:
	@for s in $(SERVICES); do \
		echo "=== Testing $$s ==="; \
		(cd $$s && $(GO) test -p 1 ./...) || exit 1; \
	done

build:
	@mkdir -p bin
	@for s in $(SERVICES); do \
		echo "=== Building $$s ==="; \
		(cd $$s && $(GO) build -o ../bin/$$s ./cmd/server) || exit 1; \
	done

clean:
	rm -rf bin
