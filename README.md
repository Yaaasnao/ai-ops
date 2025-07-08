# AI Ops - AWS Deployment

SlackボットとAIエージェントを使った運用自動化システムのAWSデプロイメント。

## アーキテクチャ

![Arch](image.png)

## 前提条件

- AWS CLI v2
- Docker
- Make
- 適切なAWS認証情報の設定

## セットアップ手順

### 1. リポジトリのクローンと設定

```bash
git clone <this-repo>
cd ai-ops
cp .env.example .env
```

### 2. AWS認証情報の設定

```bash
aws configure
# または
export AWS_PROFILE=your-profile
```

### 3. Slackアプリの設定

1. [Slack API](https://api.slack.com/apps)でアプリを作成
2. Bot Token Scopes を設定:
   - `chat:write`
   - `im:read`
   - `im:write`
   - `channels:read`
   - `groups:read`
   - `mpim:read`
3. Event Subscriptionsを有効化
4. Bot TokenとSigning Secretを取得

### 4. デプロイ

#### 完全デプロイ（推奨）

```bash
make deploy-all
```

このコマンドは以下を実行します：
1. ECRリポジトリの作成
2. Dockerイメージのビルドとプッシュ
3. VPC、DynamoDB、CloudWatch Logs、API Gateway、ECSスタックのデプロイ
4. Slack秘密情報の設定

#### 個別デプロイ

```bash
# VPCの作成
make deploy-vpc

# DynamoDBテーブルの作成
make deploy-db

# CloudWatch Logsの作成
make deploy-log

# API Gatewayの作成
make deploy-api

# ECRリポジトリの作成とイメージプッシュ
make create-ecr-repos
make push-images

# Slack秘密情報の設定
make setup-secrets

# ECSサービスのデプロイ
make deploy-ecs
```

## パラメータカスタマイズ

`cloudformation/parameters/ecs-stack-params.json`を編集してプロジェクト設定をカスタマイズできます：

```json
{
  "ParameterKey": "ProjectName",
  "ParameterValue": "your-project-name"
}
```

## ログの確認

```bash
# AI Agentのログ
make logs-ai-agent

# Greeterのログ
make logs-greeter
```

## スタック状態の確認

```bash
make status
```

## 開発環境での実行

```bash
# 開発用イメージのビルド
make dev-build

# 環境変数を設定
cp .env.example .env
# .envファイルを編集

# AI Agentをローカルで実行
make dev-run-ai-agent

# Greeterをローカルで実行
make dev-run-greeter
```

## 削除

```bash
# 全スタックの削除
make destroy-all

# 個別削除
make destroy-ecs
make destroy-api
make destroy-log
make destroy-db
make destroy-vpc
```

## トラブルシューティング

### よくある問題

1. **ECRログインエラー**
   ```bash
   make setup-aws
   ```

2. **パラメータファイルのECR URIエラー**
   ```bash
   make update-parameters
   ```

3. **Slack認証エラー**
   - Parameter StoreのSlack Token/Secretを確認
   - SlackアプリのBot Token Scopesを確認

### ログレベルの変更

CloudFormationパラメータで`DEBUG=true`に設定するか、環境変数を更新してECSサービスを再起動します。

## セキュリティ

### 機密情報の保護

このプロジェクトでは以下の機密情報管理を実施しています：

- **Slack Token/Secret**: AWS Systems Manager Parameter Storeで暗号化保存
- **AWS認証情報**: IAM RoleとECSタスクロールで管理
- **環境変数**: 本番環境では環境変数経由で注入

### GitHub公開前のセキュリティチェック

本プロジェクトをforkやcloneする前に、セキュリティチェックを実行してください：

```bash
./security-check.sh
```

### 注意事項

- **実際の認証情報は絶対にコミットしないでください**
- `.env.example`ファイルを参考に、実際の`.env`ファイルを作成してください
- `authorized_users.json.example`を参考に、実際のユーザーIDを設定してください
- 本番環境では必ずAWS Parameter Storeを使用してください

### 開発者向けセキュリティベストプラクティス

1. **認証情報の分離**: 開発環境と本番環境で異なる認証情報を使用
2. **最小権限の原則**: 必要最小限のIAMポリシーのみを付与
3. **定期的なローテーション**: トークンやシークレットの定期的な更新
4. **監査ログ**: CloudTrailでAWSアクションを記録

## ライセンス

このプロジェクトは MIT ライセンスの下で公開されています。詳細は [LICENSE](LICENSE) ファイルを参照してください。

## 貢献

1. このリポジトリをフォーク
2. 機能ブランチを作成 (`git checkout -b feature/amazing-feature`)
3. 変更をコミット (`git commit -m 'Add amazing feature'`)
4. ブランチをプッシュ (`git push origin feature/amazing-feature`)
5. プルリクエストを作成

## サポート

問題や質問がある場合は、プロジェクトのIssueページで報告してください。
