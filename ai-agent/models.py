from pydantic import BaseModel
from typing import List

# データモデル定義
class ConversationRecord(BaseModel):
    thread_hash: str
    received_at: int
    channel_id: str
    thread_timestamp: str
    user_message: str
    conclusion: str

class PromptHistory(BaseModel):
    user_message: str
    response: str

class RequestData(BaseModel):
    conversation_record: ConversationRecord
    prompt_history: List[PromptHistory]

class ResponseData(BaseModel):
    status: str
    analysis_result: dict
    agent_response: str
    conclusion: str
    timestamp: str

# コールバック用のデータモデル
class CallbackData(BaseModel):
    conversation_record: ConversationRecord
    response: str

class CallbackRequestData(BaseModel):
    """コールバック先に送信するデータ構造"""
    conversation_record: ConversationRecord
    response: str
    
    @classmethod
    def from_analysis_result(cls, original_data: RequestData, analysis_result: ResponseData) -> "CallbackRequestData":
        # 元のレコードをコピーして新しいオブジェクトを作成
        updated_record = ConversationRecord(
            thread_hash=original_data.conversation_record.thread_hash,
            received_at=original_data.conversation_record.received_at,
            channel_id=original_data.conversation_record.channel_id,
            thread_timestamp=original_data.conversation_record.thread_timestamp,
            user_message=original_data.conversation_record.user_message,
            conclusion=analysis_result.conclusion
        )
        return cls(
            conversation_record=updated_record,
            response=analysis_result.agent_response
        )
