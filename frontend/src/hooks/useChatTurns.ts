import { startTransition, useEffect, useState } from 'react';
import { ApiError } from '../services/api';
import { createConversation, deleteConversation, sendMessage } from '../services/chatService';
import type { ChatMessage, ConversationDetail, SendMessageResponse, ToolCall } from '../types/chat';

/** Pergunta em andamento (ou que falhou) de uma conversa. */
type Turn = { text: string; draft: string; tools: ToolCall[]; failed?: { message: string; limited: boolean } };

const NEW = 'new'; // chave da tela "nova conversa"
const DEFAULT_WAIT = 60;

// Fora do hook: a regra de pureza do React não aceita Date.now no corpo dele.
const deadline = (secs: number) => Date.now() + secs * 1000;
const secsLeft = (until: number) => Math.max(0, Math.ceil((until - Date.now()) / 1000));

function errorText(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.code === 'NOT_STREAM') return 'A API respondeu em um formato antigo. A pergunta pode ter sido salva: recarregue a página';
    if (e.code === 'STREAM_CUT') return 'A conexão caiu antes do fim. A pergunta pode ter sido salva: recarregue a página antes de tentar de novo';
    if (e.code === 'INTERNAL_ERROR') return 'A resposta não pôde ser salva, tente de novo';
    if (e.code === 'RATE_LIMIT_UNAVAILABLE') return 'Chat temporariamente indisponível, tente mais tarde';
    if (e.status === 429) return e.message;
    if (e.status === 503) return 'Chat indisponível: chave do LLM não configurada';
    if (e.status === 502) return 'O modelo falhou, tente de novo';
    if (e.status === 404) return 'Esta conversa não existe mais';
    return 'Não foi possível enviar a pergunta. Confira o texto e tente de novo';
  }
  return 'Sem conexão com a API';
}

const without = <T>(map: Record<string, T>, key: string) => Object.fromEntries(Object.entries(map).filter(([k]) => k !== key));

/** Envios do chat, um por conversa, para dois streams simultâneos não se misturarem. */
export function useChatTurns(here: string | null) {
  const [turns, setTurns] = useState<Record<string, Turn>>({});
  // Conversa e mensagens em memória (após enviar), para não rebuscar ao navegar de /chat para /chat/:id.
  const [local, setLocal] = useState<Record<string, ConversationDetail>>({});
  // Última resposta completa, para o leitor de tela.
  const [said, setSaid] = useState<{ key: string; text: string } | null>(null);
  // O limite é por IP: o bloqueio vale para todas as conversas; só o aviso fica na conversa de origem.
  // Prazo absoluto: timers atrasam em aba em segundo plano, então a contagem sempre recalcula pelo relógio.
  const [until, setUntil] = useState(0);
  const [left, setLeft] = useState(0);
  useEffect(() => {
    if (!until) return;
    const tick = () => setLeft(secsLeft(until));
    const t = setInterval(tick, 1000);
    document.addEventListener('visibilitychange', tick);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', tick);
    };
  }, [until]);

  const send = async (text: string, history: ChatMessage[], onDone: (res: SendMessageResponse, created: boolean) => void) => {
    const key = here ?? NEW;
    const patch = (p: Partial<Turn>) => setTurns((t) => (t[key] ? { ...t, [key]: { ...t[key], ...p } } : t));
    setTurns((t) => ({ ...t, [key]: { text, draft: '', tools: [] } }));
    setSaid(null);
    let cid = here ?? undefined;
    let created = false;
    const tools: ToolCall[] = [];
    let draft = '';
    let frame = 0;
    try {
      if (!cid) {
        cid = (await createConversation()).id;
        created = true;
      }
      const res = await sendMessage(cid, text, {
        onTool: (call) => {
          tools.push(call);
          draft = ''; // o texto até aqui era rascunho
          patch({ tools: [...tools], draft });
        },
        // Vários pedaços no mesmo quadro viram um render só.
        onDelta: (piece) => {
          draft += piece;
          frame ||= requestAnimationFrame(() => {
            frame = 0;
            patch({ draft });
          });
        },
      });
      const done = res.conversation.id;
      // Transição, como a navegação do router: saem no mesmo render, sem piscar a tela vazia.
      startTransition(() => {
        setTurns((t) => without(t, key));
        setLocal((l) => ({ ...l, [done]: { conversation: res.conversation, messages: [...history, ...res.messages] } }));
        setSaid({ key: done, text: res.messages.at(-1)?.content ?? '' });
        onDone(res, created);
      });
    } catch (e) {
      const limited = e instanceof ApiError && e.status === 429;
      if (limited) {
        const secs = e.retryAfter ?? DEFAULT_WAIT;
        setLeft(secs);
        setUntil(deadline(secs));
      }
      patch({ draft: '', tools: [], failed: { message: errorText(e), limited } });
      // Só apaga a conversa vazia se o servidor garantiu que não gravou (429/5xx); em rede/timeout pode ter gravado.
      if (created && cid && e instanceof ApiError && (e.status >= 500 || e.status === 429)) void deleteConversation(cid).catch(() => undefined);
    } finally {
      cancelAnimationFrame(frame);
    }
  };

  const forget = (id: string) => {
    setTurns((t) => without(t, id));
    setLocal((l) => without(l, id));
  };

  return { turn: turns[here ?? NEW], sent: here ? local[here] : undefined, said, left, send, forget };
}
