from fastapi import FastAPI, HTTPException, BackgroundTasks, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
import logging
from datetime import datetime
import httpx

from models import RequestData, ResponseData, CallbackRequestData
from agent import StrandMCPService
from config import Config

# グローバル設定を読み込み
config = Config.from_env()

# ログ設定
logging.basicConfig(level=getattr(logging, config.log_level))
logger = logging.getLogger(__name__)

from contextlib import asynccontextmanager

# グローバルサービスインスタンス
service = StrandMCPService(config)

@asynccontextmanager
async def lifespan(app: FastAPI):
    """アプリケーション起動時の初期化"""
    try:
        logger.info("=== アプリケーション設定 ===")
        logger.info(f"モデル: {config.model}")
        logger.info(f"ポート: {config.port}")
        logger.info(f"コールバックURL: {config.callback_url}")
        logger.info(f"ログレベル: {config.log_level}")
        logger.info(f"デバッグモード: {config.debug}")
        logger.info(f"タイムアウト: {config.timeout}秒")
        logger.info("========================")
        
        await service.setup_agent()
        logger.info("Strand MCP Service が正常に起動しました")
    except Exception as e:
        logger.error(f"起動時エラー: {e}")
    yield

app = FastAPI(title="Strand SDK K8s & AWS MCP Service", lifespan=lifespan)

@app.exception_handler(RequestValidationError)
async def validation_exception_handler(request: Request, exc: RequestValidationError):
    logger.error(f"=== リクエストバリデーションエラー ===")
    logger.error(f"URL: {request.url}")
    logger.error(f"Method: {request.method}")
    logger.error(f"Headers: {dict(request.headers)}")
    
    # リクエストボディを読み取り
    body = await request.body()
    logger.error(f"Request Body: {body.decode('utf-8') if body else 'Empty'}")
    logger.error(f"Validation Errors: {exc.errors()}")
    logger.error("=================================")
    
    return JSONResponse(
        status_code=422,
        content={"detail": exc.errors(), "body": body.decode('utf-8') if body else None}
    )

@app.post("/analyze", response_model=ResponseData)
async def analyze_conversation(data: RequestData, background_tasks: BackgroundTasks):
    """会話データを受け取ってStrand Agentで分析"""
    try:
        logger.info(f"=== 会話データを受信 ===")
        logger.info(f"thread_hash: {data.conversation_record.thread_hash}")
        logger.info(f"received_at: {data.conversation_record.received_at}")
        logger.info(f"user_message: {data.conversation_record.user_message}")
        logger.info(f"prompt_history length: {len(data.prompt_history)}")
        logger.info(f"========================")

        # まず即座にレスポンスを返すための基本的な分析
        quick_response = ResponseData(
            status="processing",
            analysis_result={"status": "受信完了", "processing": True},
            agent_response="分析を開始しました。処理完了後に結果をお送りします。",
            conclusion="分析処理中...",
            timestamp=datetime.utcnow().isoformat()
        )

        # バックグラウンドで詳細な分析を実行
        background_tasks.add_task(process_analysis_background, data)

        logger.info("即座にレスポンスを返送し、バックグラウンド処理を開始します")
        return quick_response

    except Exception as e:
        logger.error(f"分析処理エラー: {e}")
        logger.error(f"エラーの詳細: {str(e)}")
        logger.error(f"エラータイプ: {type(e)}")
        raise HTTPException(status_code=500, detail=str(e))


async def process_analysis_background(data: RequestData):
    """バックグラウンドで実行される詳細な分析処理"""
    try:
        logger.info(f"バックグラウンド分析を開始: thread_hash={data.conversation_record.thread_hash}")

        # Strand Agentで会話データを処理
        analysis_result = await service.process_conversation(data)

        # 完了した分析結果
        final_result = ResponseData(
            status="completed",
            analysis_result=analysis_result,
            agent_response=analysis_result.get("agent_response", "分析完了"),
            conclusion=analysis_result.get("conclusion", "要約がありません"),
            timestamp=datetime.utcnow().isoformat()
        )

        # 受け取り側が期待するデータ構造でコールバックデータを準備
        callback_data = CallbackRequestData.from_analysis_result(data, final_result)

        # コールバック先にPOST
        await send_callback(callback_data)

        logger.info(f"バックグラウンド分析完了: thread_hash={data.conversation_record.thread_hash}")

    except Exception as e:
        logger.error(f"バックグラウンド分析エラー: {e}")
        # エラーの場合もコールバック先に通知
        error_response = ResponseData(
            status="error",
            analysis_result={"error": str(e)},
            agent_response=f"分析中にエラーが発生しました: {str(e)}",
            recommendations=["システム管理者に連絡してください"],
            timestamp=datetime.utcnow().isoformat()
        )
        
        error_callback_data = CallbackRequestData.from_analysis_result(data, error_response)
        await send_callback(error_callback_data)


async def send_callback(callback_data: CallbackRequestData):
    """コールバック先にPOSTリクエストを送信"""
    try:
        async with httpx.AsyncClient() as client:
            response = await client.post(
                config.callback_url,
                json=callback_data.model_dump(),
                headers={"Content-Type": "application/json"},
                timeout=config.timeout
            )
            
            if response.status_code == 200:
                logger.info(f"コールバック送信成功: {config.callback_url}")
            else:
                logger.warning(f"コールバック送信失敗: {response.status_code} - {response.text}")
                
    except Exception as e:
        logger.error(f"コールバック送信エラー: {e}")


@app.post("/callback/test")
async def test_callback(data: CallbackRequestData):
    """コールバックのテスト用エンドポイント"""
    logger.info(f"テストコールバック受信: {data.model_dump()}")
    return {"status": "received", "data": data.model_dump()}

@app.get("/health")
async def health_check():
    """ヘルスチェックエンドポイント"""
    return {
        "status": "healthy",
        "agent_ready": service.agent is not None,
        "timestamp": datetime.utcnow().isoformat()
    }

@app.get("/tools")
async def list_available_tools():
    """利用可能なツールの一覧を返す"""
    if service.agent:
        return {
            "tools_count": len(service.agent.tools) if hasattr(service.agent, 'tools') else 0,
            "mcp_clients": ["kubernetes", "aws"],
            "status": "ready"
        }
    else:
        return {"status": "agent_not_ready"}

if __name__ == "__main__":
    import uvicorn
    logger.info(f"サーバーをポート {config.port} で起動します")
    uvicorn.run(app, host="0.0.0.0", port=config.port)
