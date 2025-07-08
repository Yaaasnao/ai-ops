#!/bin/bash
set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

PROJECT_NAME="ai-agent-app"
REGION="ap-northeast-1"

echo -e "${GREEN}=== AI Ops Deployment Script ===${NC}"
echo -e "${YELLOW}Project: ${PROJECT_NAME}${NC}"
echo -e "${YELLOW}Region: ${REGION}${NC}"
echo ""

# Check if AWS CLI is configured
if ! aws sts get-caller-identity > /dev/null 2>&1; then
    echo -e "${RED}Error: AWS CLI not configured or no valid credentials${NC}"
    echo "Please run 'aws configure' or set up your AWS credentials"
    exit 1
fi

AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
echo -e "${GREEN}Using AWS Account: ${AWS_ACCOUNT_ID}${NC}"

# Check required commands
for cmd in docker make; do
    if ! command -v $cmd &> /dev/null; then
        echo -e "${RED}Error: $cmd is not installed${NC}"
        exit 1
    fi
done

echo -e "${GREEN}✓ Prerequisites check passed${NC}"
echo ""

# Prompt for Slack credentials if deploying for the first time
echo -e "${YELLOW}=== Slack Configuration ===${NC}"
read -p "Do you want to setup Slack secrets? (y/n): " setup_slack

if [[ $setup_slack =~ ^[Yy]$ ]]; then
    echo "Please enter your Slack Bot Token (starts with xoxb-):"
    read -s SLACK_BOT_TOKEN
    echo "Please enter your Slack Signing Secret:"
    read -s SLACK_SIGNING_SECRET
    
    # Store in Parameter Store
    aws ssm put-parameter \
        --name "/${PROJECT_NAME}/slack/bot-token" \
        --value "$SLACK_BOT_TOKEN" \
        --type "SecureString" \
        --overwrite \
        --region $REGION
    
    aws ssm put-parameter \
        --name "/${PROJECT_NAME}/slack/signing-secret" \
        --value "$SLACK_SIGNING_SECRET" \
        --type "SecureString" \
        --overwrite \
        --region $REGION
    
    echo -e "${GREEN}✓ Slack secrets stored in Parameter Store${NC}"
fi

echo ""
echo -e "${YELLOW}=== Starting Deployment ===${NC}"

# Update parameter file with correct ECR URIs
make update-parameters

# Deploy all stacks
echo -e "${GREEN}Deploying all infrastructure...${NC}"
make deploy-all

echo ""
echo -e "${GREEN}=== Deployment Complete! ===${NC}"
echo -e "${YELLOW}Next steps:${NC}"
echo "1. Get the API Gateway URL from CloudFormation outputs"
echo "2. Configure your Slack app's Event Subscriptions URL"
echo "3. Test the deployment with a Slack message"

# Get API Gateway URL
API_URL=$(aws cloudformation describe-stacks \
    --stack-name "${PROJECT_NAME}-api" \
    --region $REGION \
    --query 'Stacks[0].Outputs[?OutputKey==`ApiGatewayUrl`].OutputValue' \
    --output text 2>/dev/null || echo "Not deployed yet")

if [ "$API_URL" != "Not deployed yet" ]; then
    echo ""
    echo -e "${GREEN}API Gateway URL: ${API_URL}${NC}"
    echo -e "${YELLOW}Configure this URL in your Slack app:${NC}"
    echo "${API_URL}/slack/events"
fi
