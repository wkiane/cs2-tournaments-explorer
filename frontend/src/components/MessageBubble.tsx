import type { ChatMessage, ToolCall } from '../types/chat';
import ToolCallChip from './ToolCallChip';

type MessageBubbleProps = { message: Pick<ChatMessage, 'role' | 'content'>; toolCalls?: ToolCall[] };

export default function MessageBubble({ message, toolCalls = [] }: MessageBubbleProps) {
  const mine = message.role === 'user';
  return (
    <div className={`flex flex-col gap-2 ${mine ? 'items-end' : 'items-start'}`}>
      <p
        className={`max-w-[85%] whitespace-pre-wrap px-4 py-3 ${
          mine ? 'bg-gold text-ink' : 'border border-line bg-panel text-paper'
        }`}
      >
        {message.content}
      </p>
      {toolCalls.length > 0 && (
        <ul aria-label="Ferramentas consultadas" className="flex max-w-[85%] flex-wrap gap-1.5">
          {toolCalls.map((c, i) => (
            <ToolCallChip key={i} call={c} />
          ))}
        </ul>
      )}
    </div>
  );
}
