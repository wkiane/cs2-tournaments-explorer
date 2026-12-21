export type ChatRole = 'user' | 'assistant';
export type ChatMessage = { role: ChatRole; content: string };
export type ToolCall = { name: string; input: Record<string, unknown> };
export type ChatRequest = { sessionId: string; messages: ChatMessage[] };
export type ChatResponse = { reply: string; toolCalls: ToolCall[] };
