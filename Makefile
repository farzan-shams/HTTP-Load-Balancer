.PHONY: build build-backend run run-backends test test-race vet fmt clean demo

BIN_DIR := bin

build:
	go build -o $(BIN_DIR)/loadbalancer main.go

build-backend:
	go build -o $(BIN_DIR)/testbackend backends/testbackend.go

build-all: build build-backend

run: build
	./$(BIN_DIR)/loadbalancer -config config.json

# Starts three demo backends on 9001-9003 in the background.
run-backends: build-backend
	./$(BIN_DIR)/testbackend -port 9001 -name A & \
	./$(BIN_DIR)/testbackend -port 9002 -name B & \
	./$(BIN_DIR)/testbackend -port 9003 -name C &

# Full local demo: backends + load balancer, all in one command.
# Ctrl+C stops the load balancer; backends are left running in the
# background (kill with: pkill -f bin/testbackend).
demo: build-all
	$(MAKE) run-backends
	sleep 1
	./$(BIN_DIR)/loadbalancer -config config.json

test:
	go test ./...

test-race:
	go test ./... -race -v

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf $(BIN_DIR)
	pkill -f bin/testbackend 2>/dev/null || true
	pkill -f bin/loadbalancer 2>/dev/null || true
