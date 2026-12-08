APPS := `find internal/app -mindepth 1 -maxdepth 1 -type d -exec basename {} \;`
TEST_PACKAGES := `go list ./... | grep -v /mocks/ | grep -v /tools/ | tr '\n' ' '`

_default:
  @just --choose

[group('run')]
run app="api":
  go run cmd/main.go -a {{app}} -c configs/{{app}}-config.yaml

[group('setup')]
deps:
  go mod tidy
  go mod vendor

[group('setup')]
init-configs:
  @for app in $(printf "{{APPS}}" | tr '\n' ' '); do \
    echo "Setting up config for $app..."; \
    if [ -f configs/$app-config.yaml ]; then \
      echo "config for $app already initialized\n"; \
    else \
      cp configs/$app-config.tpl.yaml configs/$app-config.yaml; \
    fi; \
  done

[group('test')]
test:
  @echo "Running tests..."
  @go test {{TEST_PACKAGES}} -cover

[group('test')]
test-cover:
  go test {{TEST_PACKAGES}} -cover -coverprofile=coverage.out && go tool cover -html=coverage.out

[group('test')]
lint:
  golangci-lint run
