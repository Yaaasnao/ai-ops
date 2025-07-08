import os
import dataclasses
from enum import Enum

class EnvVar(Enum):
    MODEL = "AGENT_MODEL"
    PORT = "PORT"
    CALLBACK_URL = "CALLBACK_URL"
    LOG_LEVEL = "LOG_LEVEL"
    DEBUG = "DEBUG"
    TIMEOUT = "TIMEOUT"

@dataclasses.dataclass(frozen=True)
class Config:
    model: str
    port: int
    callback_url: str
    log_level: str
    debug: bool
    timeout: float

    @classmethod
    def from_env(cls):
        return cls(
            model=os.getenv(EnvVar.MODEL.value, "apac.anthropic.claude-3-haiku-20240307-v1:0"),
            port=int(os.getenv(EnvVar.PORT.value, 8000)),
            callback_url=os.getenv(EnvVar.CALLBACK_URL.value, "http://localhost:8080/slack/agent-callback"),
            log_level=os.getenv(EnvVar.LOG_LEVEL.value, "INFO").upper(),
            debug=os.getenv(EnvVar.DEBUG.value, "false").lower() == "true",
            timeout=float(os.getenv(EnvVar.TIMEOUT.value, 30.0))
        )

    def get(self, key):
        return getattr(self, key, None)
