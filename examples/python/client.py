#!/usr/bin/env python3
"""
AI Go Gateway - Python 客户端示例
"""

import requests
import json
from typing import Optional, List, Dict, Any
from dataclasses import dataclass


@dataclass
class ChatMessage:
    role: str
    content: str


class GatewayClient:
    """AI Gateway 客户端"""
    
    def __init__(self, base_url: str, tenant_id: str, timeout: int = 30):
        self.base_url = base_url.rstrip('/')
        self.tenant_id = tenant_id
        self.timeout = timeout
        self.session = requests.Session()
        self.session.headers.update({
            'X-Tenant-ID': tenant_id,
            'Accept-Language': 'zh-CN'
        })

    def chat_completion(
        self,
        model: str,
        messages: List[Dict[str, str]],
        temperature: Optional[float] = None,
        max_tokens: Optional[int] = None,
        provider_id: Optional[str] = None
    ) -> Dict[str, Any]:
        """发送聊天完成请求"""
        url = f"{self.base_url}/v1/chat/completions"
        
        payload = {
            "model": model,
            "messages": messages
        }
        
        if temperature is not None:
            payload["temperature"] = temperature
        if max_tokens is not None:
            payload["max_tokens"] = max_tokens
        if provider_id:
            payload["provider_id"] = provider_id

        try:
            response = self.session.post(
                url,
                json=payload,
                timeout=self.timeout
            )
            response.raise_for_status()
            return response.json()
        except requests.exceptions.HTTPError as e:
            if e.response.status_code == 429:
                retry_after = e.response.headers.get('Retry-After', '30')
                raise Exception(f"Rate limit exceeded. Retry after {retry_after} seconds")
            raise

    def embedding(
        self,
        model: str,
        input_texts: List[str],
        provider_id: Optional[str] = None
    ) -> Dict[str, Any]:
        """生成嵌入向量"""
        url = f"{self.base_url}/v1/embeddings"
        
        payload = {
            "model": model,
            "input": input_texts
        }
        
        if provider_id:
            payload["provider_id"] = provider_id

        response = self.session.post(
            url,
            json=payload,
            timeout=self.timeout
        )
        response.raise_for_status()
        return response.json()

    def list_providers(self) -> Dict[str, Any]:
        """列出所有提供商"""
        url = f"{self.base_url}/v1/providers"
        response = self.session.get(url, timeout=self.timeout)
        response.raise_for_status()
        return response.json()

    def get_policy(self, tenant_id: Optional[str] = None) -> Dict[str, Any]:
        """查询租户策略"""
        tenant = tenant_id or self.tenant_id
        url = f"{self.base_url}/v1/governance/policies/{tenant}"
        response = self.session.get(url, timeout=self.timeout)
        response.raise_for_status()
        return response.json()


def main():
    """使用示例"""
    print("🚀 AI Gateway Python Client Example")
    print("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
    
    # 创建客户端
    client = GatewayClient(
        base_url="http://localhost:8443",
        tenant_id="demo-tenant"
    )

    # 1. 聊天完成
    print("\n1️⃣  Chat Completion:")
    try:
        response = client.chat_completion(
            model="gpt-4",
            messages=[
                {"role": "user", "content": "你好，介绍一下Go语言"}
            ],
            temperature=0.7,
            max_tokens=500
        )
        
        print("✅ Response:")
        print(f"   Content: {response['choices'][0]['message']['content']}")
        print(f"   Tokens: {response['usage']['total_tokens']}")
        print(f"   Latency: {response['meta']['latency_ms']}ms")
        print(f"   Provider: {response['meta'].get('provider_id', 'default')}")
        
    except Exception as e:
        print(f"❌ Error: {e}")

    # 2. 生成嵌入
    print("\n2️⃣  Embedding:")
    try:
        response = client.embedding(
            model="text-embedding-ada-002",
            input_texts=["Go语言", "Python语言"]
        )
        
        print("✅ Response:")
        print(f"   Generated {len(response['data'])} embeddings")
        if response['data']:
            print(f"   Vector dimension: {len(response['data'][0]['embedding'])}")
        
    except Exception as e:
        print(f"❌ Error: {e}")

    # 3. 列出提供商
    print("\n3️⃣  List Providers:")
    try:
        providers = client.list_providers()
        print("✅ Available Providers:")
        providers_list = providers.get('data', {}).get('providers', [])
        if not providers_list:
            providers_list = providers.get('providers', [])
        for provider in providers_list:
            print(f"   - {provider.get('id')}: {provider.get('name')} ({provider.get('status')})")
            
    except Exception as e:
        print(f"❌ Error: {e}")

    # 4. 查询策略
    print("\n4️⃣  Get Policy:")
    try:
        policy = client.get_policy()
        print("✅ Policy:")
        print(f"   Tenant ID: {policy.get('tenant_id')}")
        print(f"   Rate Limit: {policy.get('rate_limit_per_min')}")
        print(f"   Quota Remaining: {policy.get('quota_remaining')}")
    except Exception as e:
        print(f"❌ Error: {e}")

    print("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
    print("✅ Client example completed!")


if __name__ == "__main__":
    main()

