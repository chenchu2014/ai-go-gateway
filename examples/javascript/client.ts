/**
 * AI Go Gateway - TypeScript/JavaScript 客户端
 */

interface ChatMessage {
  role: 'system' | 'user' | 'assistant';
  content: string;
}

interface ChatCompletionRequest {
  model: string;
  messages: ChatMessage[];
  temperature?: number;
  max_tokens?: number;
  provider_id?: string;
}

interface ChatCompletionResponse {
  id: string;
  object: string;
  model: string;
  choices: Array<{
    index: number;
    message: ChatMessage;
    finish_reason: string;
  }>;
  usage?: {
    prompt_tokens: number;
    completion_tokens: number;
    total_tokens: number;
  };
  meta: {
    request_id: string;
    provider_id?: string;
    latency_ms?: number;
  };
}

interface EmbeddingRequest {
  model: string;
  input: string[];
  provider_id?: string;
}

interface EmbeddingResponse {
  object: string;
  data: Array<{
    object: string;
    index: number;
    embedding: number[];
  }>;
  model: string;
  usage?: {
    prompt_tokens: number;
    total_tokens: number;
  };
  meta: {
    request_id: string;
    provider_id?: string;
    latency_ms?: number;
  };
}

class GatewayClient {
  private baseURL: string;
  private tenantID: string;
  private timeout: number;

  constructor(baseURL: string, tenantID: string, timeout: number = 30000) {
    this.baseURL = baseURL.replace(/\/$/, '');
    this.tenantID = tenantID;
    this.timeout = timeout;
  }

  private async request<T>(
    method: string,
    path: string,
    body?: any
  ): Promise<T> {
    const url = `${this.baseURL}${path}`;
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      'X-Tenant-ID': this.tenantID,
      'Accept-Language': 'zh-CN',
    };

    const options: RequestInit = {
      method,
      headers,
    };

    // 浏览器环境使用 AbortController，Node.js 使用 timeout
    if (typeof AbortController !== 'undefined') {
      const controller = new AbortController();
      const timeoutId = setTimeout(() => controller.abort(), this.timeout);
      options.signal = controller.signal;
    }

    if (body) {
      options.body = JSON.stringify(body);
    }

    try {
      const response = await fetch(url, options);

      if (!response.ok) {
        const error = await response.json().catch(() => ({ 
          error: { message: `HTTP ${response.status}` } 
        }));
        throw new Error(
          `API Error [${response.status}]: ${JSON.stringify(error)}`
        );
      }

      return response.json();
    } catch (error: any) {
      if (error.name === 'AbortError') {
        throw new Error('Request timeout');
      }
      throw error;
    }
  }

  async chatCompletion(
    request: ChatCompletionRequest
  ): Promise<ChatCompletionResponse> {
    return this.request<ChatCompletionResponse>(
      'POST',
      '/v1/chat/completions',
      request
    );
  }

  async embedding(request: EmbeddingRequest): Promise<EmbeddingResponse> {
    return this.request<EmbeddingResponse>(
      'POST',
      '/v1/embeddings',
      request
    );
  }

  async listProviders(): Promise<any> {
    return this.request('GET', '/v1/providers');
  }

  async getPolicy(tenantID?: string): Promise<any> {
    const tenant = tenantID || this.tenantID;
    return this.request('GET', `/v1/governance/policies/${tenant}`);
  }
}

// 使用示例
async function main() {
  const client = new GatewayClient(
    'http://localhost:8443',
    'demo-tenant'
  );

  console.log('🚀 AI Gateway TypeScript Client Example');
  console.log('━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');

  try {
    // 1. 聊天完成
    console.log('\n1️⃣  Chat Completion:');
    const chatResponse = await client.chatCompletion({
      model: 'gpt-4',
      messages: [
        { role: 'user', content: '你好，介绍一下Go语言' }
      ],
      temperature: 0.7,
      max_tokens: 500,
    });

    console.log('✅ Response:');
    console.log(`   Content: ${chatResponse.choices[0].message.content}`);
    console.log(`   Tokens: ${chatResponse.usage?.total_tokens}`);
    console.log(`   Latency: ${chatResponse.meta.latency_ms}ms`);
    console.log(`   Provider: ${chatResponse.meta.provider_id || 'default'}`);

    // 2. 生成嵌入
    console.log('\n2️⃣  Embedding:');
    const embResponse = await client.embedding({
      model: 'text-embedding-ada-002',
      input: ['Go语言', 'Python语言'],
    });

    console.log('✅ Response:');
    console.log(`   Generated ${embResponse.data.length} embeddings`);
    console.log(`   Dimension: ${embResponse.data[0].embedding.length}`);

    // 3. 列出提供商
    console.log('\n3️⃣  Providers:');
    const providers = await client.listProviders();
    console.log('✅ Providers:', JSON.stringify(providers, null, 2));

  } catch (error: any) {
    console.error('❌ Error:', error.message);
  }

  console.log('\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━');
  console.log('✅ Client example completed!');
}

// Node.js 使用
if (typeof require !== 'undefined' && require.main === module) {
  main();
}

export { GatewayClient };

