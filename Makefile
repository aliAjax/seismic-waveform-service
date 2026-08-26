APP=seismicd
GO?=go
.PHONY: fmt test vet build run smoke docker
fmt:; $(GO)fmt -w $$(find . -name '*.go')
test:; $(GO) test ./...
vet:; $(GO) vet ./...
build:; $(GO) build ./...
run:; $(GO) run ./cmd/seismicd
smoke: build; ./scripts/smoke.sh
docker:; docker build -t seismic-waveform-service:dev .
