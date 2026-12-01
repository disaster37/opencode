# All build/test/lint/release steps run through Dagger so local and CI
# results are identical. `fmt` stays local for a fast edit loop.
DAGGER_MODULE ?= {{.DaggerModuleName}}

.PHONY: fmt lint test build vuln ci release

fmt:
	gofmt -w .

lint:
	dagger call $(DAGGER_MODULE) lint

test:
	dagger call $(DAGGER_MODULE) test

build:
	dagger call $(DAGGER_MODULE) build

vuln:
	dagger call $(DAGGER_MODULE) vuln

ci:
	dagger call $(DAGGER_MODULE) ci

release:
	dagger call $(DAGGER_MODULE) release
