import { useState } from 'react';
import type { FormEvent, KeyboardEvent } from 'react';
import { MAX_CHARS } from '../services/chatService';

type ChatInputProps = { disabled: boolean; onSend: (text: string) => void };

export default function ChatInput({ disabled, onSend }: ChatInputProps) {
  const [text, setText] = useState('');
  const trimmed = text.trim();

  const submit = (e?: FormEvent) => {
    e?.preventDefault();
    if (disabled || !trimmed) return;
    onSend(trimmed);
    setText('');
  };
  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      submit();
    }
  };

  return (
    <form onSubmit={submit} className="flex flex-col gap-1">
      <label htmlFor="chat-input" className="sr-only">Sua pergunta</label>
      <div className="flex items-end gap-2">
        <textarea
          id="chat-input"
          rows={2}
          maxLength={MAX_CHARS}
          value={text}
          disabled={disabled}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={onKeyDown}
          placeholder="Pergunte sobre partidas, times ou campeões"
          className="min-h-14 flex-1 resize-none border border-line bg-panel px-3 py-2 text-paper placeholder:text-mist focus-visible:outline-2 focus-visible:outline-gold disabled:opacity-50"
        />
        <button
          type="submit"
          disabled={disabled || !trimmed}
          className="h-14 bg-gold px-5 font-display text-lg font-bold text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white disabled:opacity-40"
        >
          Enviar
        </button>
      </div>
      <p className="text-right text-xs text-mist" aria-live="off">
        {text.length}/{MAX_CHARS} · Enter envia, Shift+Enter quebra linha
      </p>
    </form>
  );
}
