export type ChatRole = 'user' | 'assistant';
export type ToolCall = { name: string; input: Record<string, unknown> };
export type ChatMessage = { id: number; role: ChatRole; content: string; toolCalls: ToolCall[]; createdAt: string };
export type ConversationSummary = { id: string; title: string; createdAt: string; updatedAt: string };
export type ConversationDetail = { conversation: ConversationSummary; messages: ChatMessage[] };
export type SendMessageResponse = { conversation: ConversationSummary; messages: ChatMessage[] };
