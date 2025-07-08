# デプロイメントガイド

AI Ops - AWS Deployment のデプロイメント手順

## クイックスタート

### 1. 前提条件の確認
```bash
# AWS CLI の設定確認
aws sts get-caller-identity

# Docker の動作確認
docker version

# Make の動作確認
make --version
```

### 2. 完全デプロイ
```bash
# すべてのスタックを一括デプロイ
make deploy-all
```

このコマンドは以下の順序で実行されます：
1. VPCスタックのデプロイ
2. DynamoDB/ECRスタックのデプロイ
3. CloudWatch Logsスタックのデプロイ
4. Dockerイメージのビルドとプッシュ
5. パラメータファイルの更新
6. Slack秘密情報の設定
7. ECSサービスのデプロイ
8. API Gatewayのデプロイ

## 個別デプロイ

### 1. インフラストラクチャのデプロイ
```bash
# VPCの作成
make deploy-vpc

# DynamoDB + ECRリポジトリの作成
make deploy-db

# CloudWatch Logsの作成
make deploy-log
```

### 2. Dockerイメージのプッシュ
```bash
# AWS ECRにログイン
make setup-aws

# イメージのビルドとプッシュ
make push-images

# パラメータファイルの更新
make update-parameters
```

### 3. Slack設定
```bash
# Slack Bot TokenとSigning SecretをParameter Storeに保存
make setup-secrets
```

### 4. アプリケーションのデプロイ
```bash
# ECSサービスのデプロイ
make deploy-ecs

# API Gatewayのデプロイ
make deploy-api
```

## 便利なコマンド

### 状態確認
```bash
# すべてのスタックの状態確認
make status

# ECRリポジトリのURI取得
make get-ecr-uris

# API Gateway URLの取得
make get-api-url
```

### ログ確認
```bash
# AI Agentのログをリアルタイム表示
make logs-ai-agent

# Greeterのログをリアルタイム表示
make logs-greeter
```

### 開発環境
```bash
# 開発用イメージのビルド
make dev-build

# AI Agentをローカルで実行
make dev-run-ai-agent

# Greeterをローカルで実行
make dev-run-greeter
```

## トラブルシューティング

### ECRリポジトリが見つからない
```bash
# DB stackが正しくデプロイされているか確認
make status

# ECRリポジトリのURI確認
make get-ecr-uris
```

### パラメータファイルのエラー
```bash
# パラメータファイルを再更新
make update-parameters

# パラメータファイルの内容確認
cat cloudformation/parameters/ecs-stack-params.json
```

### Slack認証エラー
```bash
# Parameter Storeの内容確認
aws ssm get-parameter --name "/ai-agent-app/slack/bot-token" --with-decryption
aws ssm get-parameter --name "/ai-agent-app/slack/signing-secret" --with-decryption

# 秘密情報を再設定
make setup-secrets
```

## 削除

### 個別削除
```bash
make destroy-ecs     # ECSサービスの削除
make destroy-api     # API Gatewayの削除
make destroy-log     # CloudWatch Logsの削除
make destroy-db      # DynamoDB + ECRの削除
make destroy-vpc     # VPCの削除
```

### 完全削除
```bash
make destroy-all     # すべてのスタックを削除
make clean           # ローカルDockerイメージの削除
```

## パラメータのカスタマイズ

各スタック用のパラメータファイルを編集できます：

- `cloudformation/parameters/vpc-stack-params.json`
- `cloudformation/parameters/db-stack-params.json`
- `cloudformation/parameters/log-stack-params.json`
- `cloudformation/parameters/api-stack-params.json`
- `cloudformation/parameters/ecs-stack-params.json`

例：プロジェクト名の変更
```json
{
  "ParameterKey": "ProjectName",
  "ParameterValue": "my-custom-project"
}
```

## セキュリティベストプラクティス

1. **Slack認証情報**: Parameter Storeで暗号化保存
2. **最小権限**: ECSタスクロールは必要な権限のみ
3. **ネットワーク**: プライベートサブネットでコンテナ実行
4. **ログ**: CloudWatch Logsで集中管理

## コスト最適化

1. **Fargateスポット**: 可用性要件に応じて設定
2. **ログ保持期間**: 7日間（必要に応じて調整）
3. **DynamoDB**: On-Demandプライシング
4. **不要リソース**: 定期的にクリーンアップ
