APP      = angedelamort/news-reader
ARTIFACT = news-reader
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
IMAGE    = $(APP):$(VERSION)
LATEST   = $(APP):latest
OUT_DIR  = dist
PLATFORM ?= linux/amd64

.PHONY: build run release clean tidy vet test docker-build tablet

build:
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(ARTIFACT) .

run:
	go run .

tablet:
	mkdir -p $(OUT_DIR)
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w -X news-reader/dailyrm/update.Version=$(VERSION)" -o $(OUT_DIR)/daily-rm-linux-armv7 ./cmd/daily-rm
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w -X news-reader/dailyrm/update.Version=$(VERSION)" -o $(OUT_DIR)/daily-suspend-linux-armv7 ./cmd/daily-suspend
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(OUT_DIR)/daily-rm-launcher-linux-armv7 ./cmd/daily-rm-launcher
	cp packaging/daily-reader-sleep $(OUT_DIR)/daily-reader-sleep

tidy:
	go mod tidy

vet:
	go vet ./...

test:
	go test ./...

docker-build:
	docker build --provenance=false --platform $(PLATFORM) --build-arg VERSION=$(VERSION) -t $(IMAGE) -t $(LATEST) .

release: docker-build tablet
	mkdir -p $(OUT_DIR)
	docker save $(IMAGE) | gzip > $(OUT_DIR)/$(ARTIFACT)-$(VERSION).tar.gz
	docker save $(LATEST) | gzip > $(OUT_DIR)/$(ARTIFACT)-latest.tar.gz

clean:
	rm -rf $(OUT_DIR) $(ARTIFACT) $(ARTIFACT).exe
