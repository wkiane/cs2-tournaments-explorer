import type { ConversationDetail, ConversationSummary, SendMessageResponse, ToolCall } from '../types/chat';
import { ApiError, fetchOk, request, StreamError } from './api';
import { readSSE } from './sse';

export const MAX_CHARS = 2000;

export const listConversations = () =>
  request<{ conversations: ConversationSummary[] }>('/conversations').then((r) => r.conversations);

export const createConversation = () => request<ConversationSummary>('/conversations', { method: 'POST' });

export const getConversation = (id: string) => request<ConversationDetail>(`/conversations/${encodeURIComponent(id)}`);

export const deleteConversation = (id: string) =>
  request<void>(`/conversations/${encodeURIComponent(id)}`, { method: 'DELETE' });

export type StreamHandlers = { onTool?: (call: ToolCall) => void; onDelta?: (text: string) => void };

// Status HTTP equivalente a cada código do evento `error`, para a tela tratar como os erros de antes do stream.
const STREAM_STATUS: Record<string, number> = { AI_ERROR: 502, CONVERSATION_NOT_FOUND: 404, INTERNAL_ERROR: 500 };

/**
 * Envia a pergunta e lê a resposta por SSE. Resolve com o evento `done`.
 * Além dos erros do contrato, lança `NOT_STREAM` (API sem streaming) e `STREAM_CUT` (conexão acabou sem `done` nem `error`).
 */
export async function sendMessage(id: string, content: string, { onTool, onDelta }: StreamHandlers = {}): Promise<SendMessageResponse> {
  const res = await fetchOk(`/conversations/${encodeURIComponent(id)}/messages`, {
    method: 'POST',
    body: JSON.stringify({ content }),
  });
  if (!res.body || !res.headers.get('Content-Type')?.includes('text/event-stream')) {
    void res.body?.cancel();
    throw new ApiError(res.status, 'NOT_STREAM', 'resposta sem streaming');
  }
  try {
    for await (const { event, data } of readSSE(res.body)) {
      if (event === 'tool') onTool?.(JSON.parse(data) as ToolCall);
      else if (event === 'delta') onDelta?.((JSON.parse(data) as { text: string }).text);
      else if (event === 'done') return JSON.parse(data) as SendMessageResponse;
      else if (event === 'error') {
        const { error } = JSON.parse(data) as { error: { code: string; message: string } };
        throw new StreamError(STREAM_STATUS[error.code] ?? 500, error.code, error.message);
      }
    }
  } catch (e) {
    if (e instanceof ApiError) throw e;
  }
  throw new ApiError(res.status, 'STREAM_CUT', 'conexão encerrada antes do fim');
}
