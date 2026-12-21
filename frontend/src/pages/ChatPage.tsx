import { useState } from 'react';
import ChatInput from '../components/ChatInput';
import MessageBubble from '../components/MessageBubble';
import { ApiError } from '../services/api';
import { sendChat } from '../services/chatService';
import type { ChatMessage, ToolCall } from '../types/chat';

type Turn = ChatMessage & { toolCalls?: ToolCall[] };

const SUGGESTIONS = ['Quanto foi a final do major?', 'Quem foi campeão?', 'Como foi a FURIA no evento?'];

function errorText(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.status === 503) return 'Chat indisponível: chave do LLM não configurada';
    if (e.status === 502) return 'O modelo falhou, tente de novo';
    return 'Não foi possível enviar a pergunta. Confira o texto e tente de novo';
  }
  return 'Sem conexão com a API';
}

export default function ChatPage() {
  const [sessionId, setSessionId] = useState(() => crypto.randomUUID());
  const [turns, setTurns] = useState<Turn[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const ask = async (history: Turn[]) => {
    setLoading(true);
    setError(null);
    try {
      const res = await sendChat(sessionId, history.map(({ role, content }) => ({ role, content })));
      setTurns([...history, { role: 'assistant', content: res.reply, toolCalls: res.toolCalls }]);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoading(false);
    }
  };

  const send = (text: string) => {
    const history: Turn[] = [...turns, { role: 'user', content: text }];
    setTurns(history);
    void ask(history);
  };

  const reset = () => {
    setTurns([]);
    setError(null);
    setSessionId(crypto.randomUUID());
  };

  return (
    <section aria-labelledby="chat-title" className="flex flex-col gap-6">
      <div className="flex items-baseline justify-between">
        <h1 id="chat-title" className="font-display text-4xl font-extrabold">Pergunte aos dados</h1>
        {turns.length > 0 && (
          <button
            type="button"
            onClick={reset}
            className="border border-line px-3 py-1 text-mist hover:text-white focus-visible:outline-2 focus-visible:outline-gold"
          >
            Nova conversa
          </button>
        )}
      </div>

      {turns.length === 0 ? (
        <div className="flex flex-col items-start gap-3 border border-dashed border-line p-8">
          <p className="text-mist">Faça uma pergunta em português sobre os majors de CS2 ou comece por uma sugestão.</p>
          <ul className="flex flex-wrap gap-2">
            {SUGGESTIONS.map((s) => (
              <li key={s}>
                <button
                  type="button"
                  disabled={loading}
                  onClick={() => send(s)}
                  className="border border-gold px-3 py-1.5 text-gold hover:bg-gold hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white disabled:opacity-40"
                >
                  {s}
                </button>
              </li>
            ))}
          </ul>
        </div>
      ) : (
        <div className="flex flex-col gap-4" aria-live="polite">
          {turns.map((t, i) => (
            <MessageBubble key={i} message={t} toolCalls={t.toolCalls} />
          ))}
        </div>
      )}

      {loading && <p role="status" className="animate-pulse text-mist">Consultando os dados…</p>}
      {error && (
        <div role="alert" className="flex items-center justify-between gap-4 border border-red-400/50 p-4 text-red-300">
          <span>{error}</span>
          <button
            type="button"
            disabled={loading}
            onClick={() => void ask(turns)}
            className="border border-red-300 px-3 py-1 hover:bg-red-300 hover:text-ink focus-visible:outline-2 focus-visible:outline-white disabled:opacity-40"
          >
            Tentar de novo
          </button>
        </div>
      )}

      <ChatInput disabled={loading} onSend={send} />
    </section>
  );
}
