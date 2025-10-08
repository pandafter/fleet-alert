SHELL := /bin/bash

.PHONY: help deps build docker run-api run-det run-mail k6 k6-test k6-test-wsl k6-speed-test tf-init tf-apply

help:
	@echo "Targets:"
	@echo "  deps        - go mod tidy en servicios"
	@echo "  build       - compila binarios locales"
	@echo "  docker      - build imágenes"
	@echo "  run-api     - go run api-ingestor"
	@echo "  run-det     - go run emergency-detector"
	@echo "  run-mail    - go run email-notifier (EMAIL_TRANSPORT=stdout por defecto)"
	@echo "  k6          - ejecutar pruebas de carga (usa API_URL=...)"
	@echo "  k6-test     - enviar 1 alerta de emergencia (usa API_URL=...)"
	@echo "  k6-test-wsl - enviar 1 alerta usando IP de WSL (172.28.138.50:8090)"
	@echo "  k6-speed-test - prueba de velocidad de envío de emails"
	@echo "  tf-init     - terraform init en infra/terraform"
	@echo "  tf-apply    - terraform apply en infra/terraform"

deps:
	cd services/api-ingestor && go mod tidy
	cd services/emergency-detector && go mod tidy
	cd services/email-notifier && go mod tidy

build:
	cd services/api-ingestor && go build ./cmd/server
	cd services/emergency-detector && go build ./cmd/worker
	cd services/email-notifier && go build ./cmd/worker

docker:
	docker build -t fleet-api:latest services/api-ingestor
	docker build -t fleet-detector:latest services/emergency-detector
	docker build -t fleet-notifier:latest services/email-notifier

run-api:
	cd services/api-ingestor && go run ./cmd/server

run-det:
	cd services/emergency-detector && go run ./cmd/worker

run-mail:
	cd services/email-notifier && EMAIL_TRANSPORT=$${EMAIL_TRANSPORT:-stdout} go run ./cmd/worker

k6-test:
	cd k6 && k6 run test-single-emergency.js

k6-test-wsl:
	cd k6 && API_URL=http://172.28.138.50:8090/events k6 run test-single-emergency.js

k6-speed-test:
	cd k6 && API_URL=http://172.28.138.50:8090/events k6 run test-email-speed.js

k6:
	cd k6 && k6 run load-1000-in-30s.js

tf-init:
	cd infra/terraform && terraform init

tf-apply:
	cd infra/terraform && terraform apply -auto-approve
