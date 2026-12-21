import type { ConversationDetail, ConversationSummary, SendMessageResponse } from '../types/chat';
import { request } from './api';

export const MAX_CHARS = 2000;

export const listConversations = () =>
  request<{ conversations: ConversationSummary[] }>('/conversations').then((r) => r.conversations);

export const createConversation = () => request<ConversationSummary>('/conversations', { method: 'POST' });

export const getConversation = (id: string) => request<ConversationDetail>(`/conversations/${encodeURIComponent(id)}`);

export const deleteConversation = (id: string) =>
  request<void>(`/conversations/${encodeURIComponent(id)}`, { method: 'DELETE' });

export const sendMessage = (id: string, content: string) =>
  request<SendMessageResponse>(`/conversations/${encodeURIComponent(id)}/messages`, {
    method: 'POST',
    body: JSON.stringify({ content }),
  });
