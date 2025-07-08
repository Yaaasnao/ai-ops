FROM --platform=linux/amd64 node:18-alpine AS mcp-builder

# Flux159のK8s MCPサーバーをインストール
RUN npm install -g mcp-server-kubernetes

FROM --platform=linux/amd64 python:3.11-slim

# 必要なツールをインストール
RUN apt-get update && apt-get install -y \
    nodejs npm curl unzip && \
    rm -rf /var/lib/apt/lists/*

# uv/uvxをインストール（EKS MCPサーバー用）
RUN curl -LsSf https://astral.sh/uv/install.sh | sh && \
    cp ~/.local/bin/uv /usr/local/bin/ && \
    cp ~/.local/bin/uvx /usr/local/bin/

# kubectl をインストール（必須！）
RUN curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl" && \
    chmod +x kubectl && \
    mv kubectl /usr/local/bin/

# AWS CLI をインストール（EKSアクセス用）
RUN curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip" && \
    unzip awscliv2.zip && \
    ./aws/install && \
    rm -rf aws awscliv2.zip

# eksctl をインストール
RUN curl --silent --location "https://github.com/weaveworks/eksctl/releases/latest/download/eksctl_$(uname -s)_amd64.tar.gz" | tar xz -C /tmp && \
    mv /tmp/eksctl /usr/local/bin

# MCPサーバーをコピー
COPY --from=mcp-builder /usr/local/lib/node_modules /usr/local/lib/node_modules
COPY --from=mcp-builder /usr/local/bin /usr/local/bin

# Python依存関係
COPY requirements.txt .
RUN pip install -r requirements.txt

COPY . .

EXPOSE 8000
CMD ["python", "main.py"]