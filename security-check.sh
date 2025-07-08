#!/bin/bash

# Security check script for GitHub publication
# This script checks for potential security issues before publishing

echo "🔍 Security Check for GitHub Publication"
echo "========================================"

# Check for potential secrets in files
echo "Checking for potential secrets..."

# Check for actual tokens/secrets (not examples)
secrets_found=false

# Check for xoxb- tokens (actual Slack bot tokens)
if grep -r "xoxb-[0-9]" . --exclude-dir=.git 2>/dev/null; then
    echo "❌ DANGER: Found actual Slack bot token(s)"
    secrets_found=true
fi

# Check for actual AWS credentials
if grep -r "AKIA[0-9A-Z]" . --exclude-dir=.git 2>/dev/null; then
    echo "❌ DANGER: Found potential AWS access key"
    secrets_found=true
fi

# Check for actual signing secrets (not examples)
if grep -r "signing[_-]secret.*[0-9a-f]{32}" . --exclude-dir=.git 2>/dev/null; then
    echo "❌ DANGER: Found potential signing secret"
    secrets_found=true
fi

# Check for .env files (should not be committed)
if find . -name ".env" -not -path "./.git/*" 2>/dev/null | grep -q .; then
    echo "❌ DANGER: Found .env file(s) - these should not be committed"
    secrets_found=true
fi

# Check for authorized_users.json (should not be committed)
if find . -name "authorized_users.json" -not -path "./.git/*" 2>/dev/null | grep -q .; then
    echo "❌ DANGER: Found authorized_users.json - this should not be committed"
    secrets_found=true
fi

if [ "$secrets_found" = false ]; then
    echo "✅ No obvious secrets found"
else
    echo ""
    echo "⚠️  Please remove or secure these files before publishing to GitHub"
    echo "   Consider using git-secrets or similar tools for additional protection"
    exit 1
fi

echo ""
echo "📋 Files to double-check manually:"
echo "- CloudFormation parameters files"
echo "- Any hardcoded URLs or endpoints"
echo "- Log files that might contain sensitive data"

echo ""
echo "✅ Security check completed"
echo "🚀 Ready for GitHub publication (after manual review)"
