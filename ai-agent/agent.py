
import logging
from datetime import datetime
from mcp import stdio_client, StdioServerParameters
from strands import Agent, tool
from strands.tools.mcp import MCPClient
from strands_tools import current_time
import boto3

from models import  RequestData
from config import Config

# ログ設定
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class StrandMCPService:
    """Strand SDKを使用したMCPサービス"""

    def __init__(self, config: Config):
        self.agent = None
        self.k8s_mcp_client = None
        self.aws_eks_client = None
        self.config = config

        # AWS認証情報の確認
        self._verify_aws_credentials()

    def _verify_aws_credentials(self):
        """AWS認証情報を確認"""
        try:
            sts = boto3.client('sts')
            identity = sts.get_caller_identity()
            logger.info(f"AWS Identity確認: Account={identity.get('Account')}, ARN={identity.get('Arn')}")
        except Exception as e:
            logger.error(f"AWS認証エラー: {e}")
            raise
    
    async def setup_agent(self):
        """Strand Agentをセットアップ"""
        try:
            # K8s MCPクライアントのセットアップ
            self.k8s_mcp_client = MCPClient(lambda: stdio_client(
                StdioServerParameters(
                    command="mcp-server-kubernetes",  # 事前インストール済み
                    args=[]
                )
            ))

            # AWS EKS MCPクライアントのセットアップ
            self.aws_eks_client = MCPClient(lambda: stdio_client(
                StdioServerParameters(
                    command="uvx",  # 事前インストール済み
                    args=[
                        "awslabs.eks-mcp-server@latest",
                        "--allow-write",
                        "--allow-sensitive-data-access"
                    ]
                )
            ))

            # MCPクライアントからツールを取得
            with self.k8s_mcp_client:
                k8s_tools = self.k8s_mcp_client.list_tools_sync()

            with self.aws_eks_client:
                aws_tools = self.aws_eks_client.list_tools_sync()

            # カスタムツールを定義
            @tool
            def analyze_conversation_context(conversation_data: dict) -> dict:
                """
                会話データを分析してコンテキストを抽出

                Args:
                    conversation_data: 会話データの辞書

                Returns:
                    dict: 分析結果
                """
                try:
                    # 技術的キーワードの抽出
                    tech_keywords = []
                    all_messages = [conversation_data.get("user_message", "")]

                    tech_terms = [
                        "pod", "deployment", "service", "ingress", "namespace",
                        "cpu", "memory", "storage", "error", "restart", "scale",
                        "aws", "ec2", "s3", "lambda", "rds", "cloudwatch"
                    ]

                    for message in all_messages:
                        for term in tech_terms:
                            if term.lower() in message.lower():
                                tech_keywords.append(term)

                    return {
                        "technical_keywords": list(set(tech_keywords)),
                        "message_length": len(conversation_data.get("user_message", "")),
                        "analysis_timestamp": datetime.utcnow().isoformat()
                    }
                except Exception as e:
                    return {"error": str(e)}

            # Strand Agentを作成
            self.agent = Agent(
                model=self.config.model,
                tools=[
                    *k8s_tools,
                    *aws_tools,
                    current_time,
                    analyze_conversation_context
                ],
                system_prompt="""
                あなたはK8sとAWSの専門知識を持つAIアシスタントです。
                会話データを分析し、技術的な洞察と推奨事項を提供してください。
                なお、AWSリソースの作成や変更は行わず、情報の取得と分析に限定します。

                利用可能なツール:
                - K8sクラスターの監視と管理
                - AWS リソースの確認と操作
                - 会話コンテキストの分析

                日本語で回答してください。
                """
            )

            logger.info("Strand Agent with K8s & AWS MCP tools のセットアップが完了しました")

        except Exception as e:
            logger.error(f"Agent セットアップエラー: {e}")
            raise

    async def process_conversation(self, data: RequestData) -> dict:
        """会話データを処理してレスポンスを生成"""
        try:
            # 会話データを構造化
            conversation_context = {
                "thread_hash": data.conversation_record.thread_hash,
                "user_message": data.conversation_record.user_message,
                "conclusion": data.conversation_record.conclusion,
                "history_count": len(data.prompt_history),
                "channel_id": data.conversation_record.channel_id
            }

            # Agentに質問を投げる
            query = f"""
            以下の会話データを分析してください：

            最新のユーザーメッセージ: {data.conversation_record.user_message}
            前回のボット応答: {data.conversation_record.conclusion}
            会話履歴数: {len(data.prompt_history)}

            この会話に基づいて：
            1. 技術的なコンテキストを分析
            2. K8sやAWSリソースの状態確認が必要かどうか判断
            3. 適切な推奨事項を提供

            分析結果を日本語で提供してください。なお、直接ユーザーにあなたの回答を返します。
            また要約を最後に短く改行して追加してください。
            """

            # Agentを実行
            result = self.agent(query)

            # レスポンスメッセージを安全に取得
            response_message = ""
            if hasattr(result, 'message'):
                response_message = str(result.message)
            elif hasattr(result, 'content'):
                response_message = str(result.content)
            else:
                response_message = str(result)

            return {
                "agent_response": response_message,
                "conversation_context": conversation_context,
                "processing_timestamp": datetime.utcnow().isoformat(),
                "conclusion": self.get_conclusion(response_message)
            }

        except Exception as e:
            logger.error(f"会話処理エラー: {e}")
            return {"error": str(e)}
        
    @staticmethod
    def get_conclusion(message) -> str:
        """テキストの最後の行を抽出して要約とする"""
        if isinstance(message, str):
            return message.strip().split("\n")[-1]
        elif isinstance(message, dict):
            # 辞書の場合は適切な値を抽出
            if 'content' in message:
                return str(message['content']).strip().split("\n")[-1]
            elif 'text' in message:
                return str(message['text']).strip().split("\n")[-1]
            else:
                return str(message)
        else:
            return str(message)
