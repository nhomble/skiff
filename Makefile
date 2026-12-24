PROG 		:= skiff
LDFLAGS		:= -w -s
GOOS		?= $(shell go env GOOS)
GOARCH		?= $(shell go env GOARCH)
CGO_ENABLED	?= 0

# Output file with platform suffix if cross-compiling
ifeq ($(GOOS),windows)
    OUTPUT = $(PROG)-$(GOOS)-$(GOARCH).exe
else
    OUTPUT = $(PROG)-$(GOOS)-$(GOARCH)
endif

# Use simple name for native build. GOHOSTOS, not GOOS: make 4.4 and later pass
# GOOS=... from the command line on to $(shell).
ifeq ($(GOOS),$(shell go env GOHOSTOS))
ifeq ($(GOARCH),$(shell go env GOHOSTARCH))
    OUTPUT = $(PROG)
endif
endif

.PHONY: build image test/unit clean fmt examples report test

all: build

build:
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o $(OUTPUT) ./cmd/skiff

image:
	docker build -t $(PROG) .

fmt:
	go fmt ./...

clean:
	rm -f $(PROG) $(PROG)-*

test/unit:
	go test ./...

# Runs every example. Needs conftest, helm and jq.
examples: build
	set -e; for example in examples/*/run.sh; do echo "== $$example"; $$example; done

test: build test/unit examples
	@echo "All tests passed"

report: build
	./examples/html-report/run.sh

K8S_VERSION ?= v1.38.0

.PHONY: schema
schema:
	curl -fsSL https://raw.githubusercontent.com/kubernetes/kubernetes/$(K8S_VERSION)/api/openapi-spec/swagger.json | gzip -9 > pkg/k8s/openapi/swagger.json.gz
