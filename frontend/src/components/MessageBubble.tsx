import { memo } from 'react';
import type { ChatMessage, ToolCall } from '../types/chat';
import Markdown from './Markdown';
import ToolCallChip from './ToolCallChip';

type MessageBubbleProps = { message: Pick<ChatMessage, 'role' | 'content'>; toolCalls?: ToolCall[] };

function MessageBubble({ message, toolCalls = [] }: MessageBubbleProps) {
  const mine = message.role === 'user';
  return (
    <div className={`flex flex-col gap-2 ${mine ? 'items-end' : 'items-start'}`}>
      {mine ? (
        <p className="max-w-[85%] whitespace-pre-wrap bg-gold px-4 py-3 text-ink">{message.content}</p>
      ) : message.content && (
        <div className="min-w-0 max-w-[85%] wrap-break-word border border-line bg-panel px-4 py-3 text-paper">
          <Markdown>{message.content}</Markdown>
        </div>
      )}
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

// memo: durante o streaming, as mensagens antigas não reprocessam o markdown.
export default memo(MessageBubble);
