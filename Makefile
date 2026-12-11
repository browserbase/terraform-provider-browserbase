.PHONY: build test testacc check package install-local
VERSION ?= 0.2.0-beta.1
PROVIDER_SOURCE ?= registry.terraform.io/browserbase/browserbase-policies-webhooks

build:
	go build -trimpath -ldflags="-X main.version=$(VERSION) -X main.providerAddress=$(PROVIDER_SOURCE)" -o bin/terraform-provider-browserbase-policies-webhooks .
test:
	TF_ACC= go test -race ./...
testacc:
	TF_ACC=1 TF_ACC_TERRAFORM_PATH="$$(command -v terraform)" go test -v ./internal/provider -run "TestAcc|TestNativeProjectAliases" -count=1
check:
	go vet ./...
	go mod verify
package:
	VERSION=$(VERSION) PROVIDER_SOURCE=$(PROVIDER_SOURCE) python3 scripts/package_release.py
install-local: build
	python3 scripts/install_local.py
