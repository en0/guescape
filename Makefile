.PHONY: watch-tests tests build-release


tests:
	@go test ./...

watch-tests:
	@while true; do \
		find . -name '*.go' | entr -d -c go test ./...; \
		[ $$? -eq 2 ] || break; \
	done

build-release:
	@GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o guescape_windows_amd64.exe .
	@GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o guescape_linux_amd64 .
