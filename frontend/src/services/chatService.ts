import type { ChatMessage, ChatResponse } from '../types/chat';
import { request } from './api';

export const MAX_MESSAGES = 20;

/** Envia só as últimas 20 mensagens, começando por uma de user (contrato: 1-20 itens). */
export function sendChat(sessionId: string, history: ChatMessage[]): Promise<ChatResponse> {
  let messages = history.slice(-MAX_MESSAGES);
  const firstUser = messages.findIndex((m) => m.role === 'user');
  messages = firstUser > 0 ? messages.slice(firstUser) : messages;
  return request<ChatResponse>('/chat', { method: 'POST', body: JSON.stringify({ sessionId, messages }) });
}
