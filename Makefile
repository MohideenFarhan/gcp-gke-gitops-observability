IMAGE ?= tasks-api
TAG   ?= dev
PORT  ?= 8080

.PHONY: run test vet build docker-build docker-run kustomize-dev kustomize-prod \
        tf-fmt tf-validate lint clean

run: ## Run the service locally
	PORT=$(PORT) VERSION=$(TAG) go run ./cmd/server

test: ## Run unit tests
	go test ./... -count=1

vet: ## Static analysis
	go vet ./...

build: ## Build a static binary into ./bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/server

docker-build: ## Build the container image
	docker build --build-arg VERSION=$(TAG) -t $(IMAGE):$(TAG) .

docker-run: docker-build ## Run the container image locally
	docker run --rm -p $(PORT):8080 $(IMAGE):$(TAG)

kustomize-dev: ## Render the dev overlay
	kubectl kustomize k8s/overlays/dev

kustomize-prod: ## Render the prod overlay
	kubectl kustomize k8s/overlays/prod

tf-fmt: ## Format Terraform
	terraform -chdir=terraform fmt -recursive

tf-validate: ## Validate Terraform (no cloud calls)
	terraform -chdir=terraform init -backend=false -input=false
	terraform -chdir=terraform validate

lint: vet ## Run all local checks that do not need cloud access
	python3 -c "import glob,yaml; [yaml.safe_load(open(f)) for f in glob.glob('k8s/**/*.yaml', recursive=True) + glob.glob('ansible/*.yml') + ['cloudbuild.yaml', '.github/workflows/ci-cd.yaml']]; print('YAML OK')"

clean:
	rm -rf bin
