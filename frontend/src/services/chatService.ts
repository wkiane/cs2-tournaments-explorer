import type { ChatMessage, ChatResponse } from '../types/chat';
import { request } from './api';

export const MAX_MESSAGES = 20;
export const MAX_CHARS = 2000;

/** Descarta assistant vazio, trunca content em 2000 e envia só as últimas 20 mensagens, começando por uma de user (contrato: 1-20 itens). */
export function sendChat(sessionId: string, history: ChatMessage[]): Promise<ChatResponse> {
  let messages = history
    .filter((m) => m.role === 'user' || m.content.length > 0)
    .map((m) => ({ ...m, content: m.content.slice(0, MAX_CHARS) }))
    .slice(-MAX_MESSAGES);
  const firstUser = messages.findIndex((m) => m.role === 'user');
  messages = firstUser > 0 ? messages.slice(firstUser) : messages;
  return request<ChatResponse>('/chat', { method: 'POST', body: JSON.stringify({ sessionId, messages }) });
}
