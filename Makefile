# AWS AI Ops - Makefile for CloudFormation Deployment

# Variables
REGION := ap-northeast-1
PROJECT_NAME := ai-agent-app
AWS_ACCOUNT_ID := $(shell aws sts get-caller-identity --query Account --output text)
ECR_REGISTRY := $(AWS_ACCOUNT_ID).dkr.ecr.$(REGION).amazonaws.com

# Stack Names
VPC_STACK := $(PROJECT_NAME)-vpc
DB_STACK := $(PROJECT_NAME)-db
LOG_STACK := $(PROJECT_NAME)-log
API_STACK := $(PROJECT_NAME)-api
ECS_STACK := $(PROJECT_NAME)-ecs

# CloudFormation Templates
VPC_TEMPLATE := cloudformation/vpc-stack.yml
DB_TEMPLATE := cloudformation/db-stack.yml
LOG_TEMPLATE := cloudformation/log-stack.yml
API_TEMPLATE := cloudformation/api-stack.yml
ECS_TEMPLATE := cloudformation/ecs-stack.yml

# Parameter Files
VPC_PARAMS := cloudformation/parameters/vpc-stack-params.json
DB_PARAMS := cloudformation/parameters/db-stack-params.json
LOG_PARAMS := cloudformation/parameters/log-stack-params.json
API_PARAMS := cloudformation/parameters/api-stack-params.json
ECS_PARAMS := cloudformation/parameters/ecs-stack-params.json

# Docker Images
AI_AGENT_IMAGE := $(ECR_REGISTRY)/$(PROJECT_NAME)/ai-agent:latest
GREETER_IMAGE := $(ECR_REGISTRY)/$(PROJECT_NAME)/greeter:latest

# ECS Service Names
ECS_CLUSTER := $(PROJECT_NAME)-cluster
AI_AGENT_SERVICE := $(PROJECT_NAME)-ai-agent
GREETER_SERVICE := $(PROJECT_NAME)-greeter

# Colors for output
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
NC := \033[0m # No Color

.PHONY: help setup-aws build-images push-images deploy-all deploy-vpc deploy-db deploy-log deploy-api deploy-ecs destroy-all clean get-ecr-uris get-api-url update-parameters update-ecs-services wait-for-deployment deploy-and-update full-deploy check-ecs-status update-ai-agent update-greeter build-and-deploy-ai-agent build-and-deploy-greeter

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup-aws: ## Setup AWS CLI and ECR login
	@echo "$(GREEN)Setting up AWS CLI and ECR login...$(NC)"
	aws ecr get-login-password --region $(REGION) | docker login --username AWS --password-stdin $(ECR_REGISTRY)

create-ecr-repos: ## Create ECR repositories (run after DB stack deployment)
	@echo "$(GREEN)Creating ECR repositories...$(NC)"
	@echo "Note: ECR repositories are created as part of the DB stack"
	@echo "If you need to create them manually:"
	@echo "aws ecr create-repository --repository-name $(PROJECT_NAME)/ai-agent --region $(REGION)"
	@echo "aws ecr create-repository --repository-name $(PROJECT_NAME)/greeter --region $(REGION)"

build-images: ## Build Docker images
	@echo "$(GREEN)Building Docker images for Linux/AMD64...$(NC)"
	@echo "Building AI Agent image..."
	docker build --platform linux/amd64 -t ai-agent:latest ./ai-agent/
	docker tag ai-agent:latest $(AI_AGENT_IMAGE)
	
	@echo "Building Greeter image..."
	docker build --platform linux/amd64 -t greeter:latest ./greeter/
	docker tag greeter:latest $(GREETER_IMAGE)

push-images: setup-aws build-images ## Push Docker images to ECR
	@echo "$(GREEN)Pushing Docker images to ECR...$(NC)"
	docker push $(AI_AGENT_IMAGE)
	docker push $(GREETER_IMAGE)

update-parameters: ## Update ECR URIs in parameter file
	@echo "$(GREEN)Updating parameter file with ECR URIs...$(NC)"
	@cp $(ECS_PARAMS) $(ECS_PARAMS).bak
	@sed 's|REPLACE_AI_AGENT_URI|$(AI_AGENT_IMAGE)|g; s|REPLACE_GREETER_URI|$(GREETER_IMAGE)|g' $(ECS_PARAMS).bak > $(ECS_PARAMS)
	@echo "Updated $(ECS_PARAMS) with:"
	@echo "  AI Agent: $(AI_AGENT_IMAGE)"
	@echo "  Greeter:  $(GREETER_IMAGE)"

deploy-vpc: ## Deploy VPC stack
	@echo "$(GREEN)Deploying VPC stack...$(NC)"
	aws cloudformation deploy \
		--template-file $(VPC_TEMPLATE) \
		--stack-name $(VPC_STACK) \
		--parameter-overrides file://$(VPC_PARAMS) \
		--region $(REGION) \
		--capabilities CAPABILITY_IAM

deploy-db: ## Deploy DynamoDB stack
	@echo "$(GREEN)Deploying DynamoDB stack...$(NC)"
	aws cloudformation deploy \
		--template-file $(DB_TEMPLATE) \
		--stack-name $(DB_STACK) \
		--parameter-overrides file://$(DB_PARAMS) \
		--region $(REGION) \
		--capabilities CAPABILITY_IAM

deploy-log: ## Deploy CloudWatch Logs stack
	@echo "$(GREEN)Deploying CloudWatch Logs stack...$(NC)"
	aws cloudformation deploy \
		--template-file $(LOG_TEMPLATE) \
		--stack-name $(LOG_STACK) \
		--parameter-overrides file://$(LOG_PARAMS) \
		--region $(REGION) \
		--capabilities CAPABILITY_IAM

deploy-api: ## Deploy API Gateway stack
	@echo "$(GREEN)Deploying API Gateway stack...$(NC)"
	aws cloudformation deploy \
		--template-file $(API_TEMPLATE) \
		--stack-name $(API_STACK) \
		--parameter-overrides file://$(API_PARAMS) \
		--region $(REGION) \
		--capabilities CAPABILITY_IAM

setup-secrets: ## Setup Slack secrets in Parameter Store
	@echo "$(GREEN)Setting up Slack secrets in Parameter Store...$(NC)"
	@echo "$(YELLOW)Please enter your Slack Bot Token:$(NC)"
	@read -s SLACK_BOT_TOKEN && \
	aws ssm put-parameter \
		--name "/$(PROJECT_NAME)/slack/bot-token" \
		--value "$$SLACK_BOT_TOKEN" \
		--type "SecureString" \
		--overwrite \
		--region $(REGION)
	@echo "$(YELLOW)Please enter your Slack Signing Secret:$(NC)"
	@read -s SLACK_SIGNING_SECRET && \
	aws ssm put-parameter \
		--name "/$(PROJECT_NAME)/slack/signing-secret" \
		--value "$$SLACK_SIGNING_SECRET" \
		--type "SecureString" \
		--overwrite \
		--region $(REGION)
	@echo "$(GREEN)Secrets stored in Parameter Store$(NC)"

deploy-ecs: update-parameters ## Deploy ECS stack
	@echo "$(GREEN)Deploying ECS stack...$(NC)"
	aws cloudformation deploy \
		--template-file $(ECS_TEMPLATE) \
		--stack-name $(ECS_STACK) \
		--parameter-overrides file://$(ECS_PARAMS) \
		--region $(REGION) \
		--capabilities CAPABILITY_IAM

deploy-all: deploy-vpc deploy-db deploy-log setup-aws push-images update-parameters setup-secrets deploy-ecs deploy-api ## Deploy all stacks
	@echo "$(GREEN)All stacks deployed successfully!$(NC)"
	@echo "$(YELLOW)Next steps:$(NC)"
	@echo "1. Get the API Gateway URL from the outputs"
	@echo "2. Configure your Slack app webhook URL"

destroy-ecs: ## Destroy ECS stack
	@echo "$(RED)Destroying ECS stack...$(NC)"
	aws cloudformation delete-stack --stack-name $(ECS_STACK) --region $(REGION)

destroy-api: ## Destroy API Gateway stack
	@echo "$(RED)Destroying API Gateway stack...$(NC)"
	aws cloudformation delete-stack --stack-name $(API_STACK) --region $(REGION)

destroy-log: ## Destroy CloudWatch Logs stack
	@echo "$(RED)Destroying CloudWatch Logs stack...$(NC)"
	aws cloudformation delete-stack --stack-name $(LOG_STACK) --region $(REGION)

destroy-db: ## Destroy DynamoDB stack
	@echo "$(RED)Destroying DynamoDB stack...$(NC)"
	aws cloudformation delete-stack --stack-name $(DB_STACK) --region $(REGION)

destroy-vpc: ## Destroy VPC stack
	@echo "$(RED)Destroying VPC stack...$(NC)"
	aws cloudformation delete-stack --stack-name $(VPC_STACK) --region $(REGION)

destroy-all: destroy-ecs destroy-api destroy-log destroy-db destroy-vpc ## Destroy all stacks
	@echo "$(RED)All stacks destroyed!$(NC)"

clean: ## Clean up local Docker images
	@echo "$(GREEN)Cleaning up local Docker images...$(NC)"
	docker rmi ai-agent:latest $(AI_AGENT_IMAGE) || true
	docker rmi greeter:latest $(GREETER_IMAGE) || true

get-ecr-uris: ## Get ECR repository URIs from DB stack
	@echo "$(GREEN)ECR Repository URIs:$(NC)"
	@echo "AI Agent: $(shell aws cloudformation describe-stacks --stack-name $(DB_STACK) --region $(REGION) --query 'Stacks[0].Outputs[?OutputKey==`AIAgentRepositoryUri`].OutputValue' --output text)"
	@echo "Greeter:  $(shell aws cloudformation describe-stacks --stack-name $(DB_STACK) --region $(REGION) --query 'Stacks[0].Outputs[?OutputKey==`GreeterRepositoryUri`].OutputValue' --output text)"

get-api-url: ## Get API Gateway URL
	@echo "$(GREEN)API Gateway URL:$(NC)"
	@aws cloudformation describe-stacks --stack-name $(API_STACK) --region $(REGION) --query 'Stacks[0].Outputs[?OutputKey==`ApiGatewayUrl`].OutputValue' --output text 2>/dev/null || echo "API stack not deployed yet"

status: ## Show status of all stacks
	@echo "$(GREEN)Stack Status:$(NC)"
	@aws cloudformation describe-stacks --region $(REGION) --query 'Stacks[?contains(StackName, `$(PROJECT_NAME)`)].{Name:StackName,Status:StackStatus}' --output table || echo "No stacks found"

logs-ai-agent: ## Get AI Agent logs
	@echo "$(GREEN)Getting AI Agent logs...$(NC)"
	aws logs tail /ecs/$(PROJECT_NAME)-ai-agent --region $(REGION) --follow

logs-greeter: ## Get Greeter logs
	@echo "$(GREEN)Getting Greeter logs...$(NC)"
	aws logs tail /ecs/$(PROJECT_NAME)-greeter --region $(REGION) --follow

# Development targets
dev-build: ## Build images for development
	@echo "$(GREEN)Building development images...$(NC)"
	docker build -t ai-agent:dev ./ai-agent/
	docker build -t greeter:dev ./greeter/

dev-run-ai-agent: ## Run AI Agent locally
	@echo "$(GREEN)Running AI Agent locally...$(NC)"
	docker run -p 8000:8000 --env-file .env ai-agent:dev

dev-run-greeter: ## Run Greeter locally
	@echo "$(GREEN)Running Greeter locally...$(NC)"
	docker run -p 8080:8080 --env-file .env greeter:dev

update-ecs-services: ## Force update ECS services to use new images
	@echo "$(GREEN)Updating ECS services with new images...$(NC)"
	@echo "Updating AI Agent service..."
	aws ecs update-service \
		--cluster $(ECS_CLUSTER) \
		--service $(AI_AGENT_SERVICE) \
		--force-new-deployment \
		--region $(REGION)
	@echo "Updating Greeter service..."
	aws ecs update-service \
		--cluster $(ECS_CLUSTER) \
		--service $(GREETER_SERVICE) \
		--force-new-deployment \
		--region $(REGION)
	@echo "$(GREEN)ECS services update initiated$(NC)"

wait-for-deployment: ## Wait for ECS deployments to complete
	@echo "$(GREEN)Waiting for deployments to complete...$(NC)"
	@echo "Waiting for AI Agent service..."
	aws ecs wait services-stable \
		--cluster $(ECS_CLUSTER) \
		--services $(AI_AGENT_SERVICE) \
		--region $(REGION)
	@echo "Waiting for Greeter service..."
	aws ecs wait services-stable \
		--cluster $(ECS_CLUSTER) \
		--services $(GREETER_SERVICE) \
		--region $(REGION)
	@echo "$(GREEN)All deployments completed$(NC)"

deploy-and-update: push-images update-ecs-services ## Push images and update ECS services
	@echo "$(GREEN)Images pushed and ECS services updated!$(NC)"

full-deploy: push-images update-ecs-services wait-for-deployment ## Push images, update services and wait for completion
	@echo "$(GREEN)Full deployment completed!$(NC)"

check-ecs-status: ## Check ECS services status
	@echo "$(GREEN)ECS Services Status:$(NC)"
	@echo "AI Agent Service:"
	@aws ecs describe-services \
		--cluster $(ECS_CLUSTER) \
		--services $(AI_AGENT_SERVICE) \
		--region $(REGION) \
		--query 'services[0].{Status:status,Running:runningCount,Desired:desiredCount,Deployments:deployments[0].status}' \
		--output table || echo "Service not found"
	@echo "Greeter Service:"
	@aws ecs describe-services \
		--cluster $(ECS_CLUSTER) \
		--services $(GREETER_SERVICE) \
		--region $(REGION) \
		--query 'services[0].{Status:status,Running:runningCount,Desired:desiredCount,Deployments:deployments[0].status}' \
		--output table || echo "Service not found"

update-ai-agent: ## Update only AI Agent service
	@echo "$(GREEN)Updating AI Agent service...$(NC)"
	aws ecs update-service \
		--cluster $(ECS_CLUSTER) \
		--service $(AI_AGENT_SERVICE) \
		--force-new-deployment \
		--region $(REGION)
	@echo "$(GREEN)AI Agent service update initiated$(NC)"

update-greeter: ## Update only Greeter service
	@echo "$(GREEN)Updating Greeter service...$(NC)"
	aws ecs update-service \
		--cluster $(ECS_CLUSTER) \
		--service $(GREETER_SERVICE) \
		--force-new-deployment \
		--region $(REGION)
	@echo "$(GREEN)Greeter service update initiated$(NC)"

build-and-deploy-ai-agent: ## Build, push and update AI Agent only
	@echo "$(GREEN)Building AI Agent image...$(NC)"
	docker build --platform linux/amd64 -t ai-agent:latest ./ai-agent/
	docker tag ai-agent:latest $(AI_AGENT_IMAGE)
	@echo "$(GREEN)Pushing AI Agent image...$(NC)"
	docker push $(AI_AGENT_IMAGE)
	@echo "$(GREEN)Updating AI Agent service...$(NC)"
	$(MAKE) update-ai-agent

build-and-deploy-greeter: ## Build, push and update Greeter only
	@echo "$(GREEN)Building Greeter image...$(NC)"
	docker build --platform linux/amd64 -t greeter:latest ./greeter/
	docker tag greeter:latest $(GREETER_IMAGE)
	@echo "$(GREEN)Pushing Greeter image...$(NC)"
	docker push $(GREETER_IMAGE)
	@echo "$(GREEN)Updating Greeter service...$(NC)"
	$(MAKE) update-greeter
