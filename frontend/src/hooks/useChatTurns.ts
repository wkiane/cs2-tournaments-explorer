import { startTransition, useEffect, useRef, useState } from 'react';
import { ApiError, StreamError } from '../services/api';
import { createConversation, deleteConversation, getConversation, sendMessage } from '../services/chatService';
import type { ChatMessage, ConversationDetail, ConversationSummary, SendMessageResponse, ToolCall } from '../types/chat';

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
    if (e instanceof StreamError && e.code === 'INTERNAL_ERROR') return 'A resposta não pôde ser salva, tente de novo';
    if (e.code === 'RATE_LIMIT_UNAVAILABLE') return 'Chat temporariamente indisponível, tente mais tarde';
    if (e.status === 429) return e.message;
    if (e.status === 503) return 'Chat indisponível: chave do LLM não configurada';
    if (e.status === 502) return 'O modelo falhou, tente de novo';
    if (e.status === 404) return 'Esta conversa não existe mais';
    if (e.status >= 500) return 'O servidor falhou, tente de novo';
    return 'Não foi possível enviar a pergunta. Confira o texto e tente de novo';
  }
  return 'Sem conexão com a API';
}

const without = <T>(map: Record<string, T>, key: string) => Object.fromEntries(Object.entries(map).filter(([k]) => k !== key));

/**
 * Envios do chat, um por conversa, para dois streams simultâneos não se misturarem.
 * `onRefresh` recebe o resumo relido do servidor depois de uma falha.
 */
export function useChatTurns(here: string | null, onRefresh: (c: ConversationSummary) => void) {
  const [turns, setTurns] = useState<Record<string, Turn>>({});
  // Conversa e mensagens em memória (após enviar), para não rebuscar ao navegar de /chat para /chat/:id.
  const [local, setLocal] = useState<Record<string, ConversationDetail>>({});
  // Última resposta completa, para o leitor de tela.
  const [said, setSaid] = useState<{ key: string; text: string } | null>(null);
  // Conversas cuja releitura falhou: o cache sai quando o usuário sair delas.
  const [stale, setStale] = useState<string[]>([]);
  // Geração por conversa: um envio novo ou a exclusão invalidam o que ainda está a caminho.
  const generation = useRef(new Map<string, number>());
  const bump = (id: string) => {
    const next = (generation.current.get(id) ?? 0) + 1;
    generation.current.set(id, next);
    return next;
  };

  // Ajuste durante o render ao trocar de conversa.
  const [seen, setSeen] = useState(here);
  if (seen !== here) {
    setSeen(here);
    // A resposta é anunciada uma vez só. Exceção: a tela nova virando /chat/:id, que é a mesma visita.
    if (said && !(seen === null && said.key === here)) setSaid(null);
    if (seen && stale.includes(seen)) {
      setLocal((l) => without(l, seen));
      setStale((s) => s.filter((x) => x !== seen));
    }
  }
  // O limite é por IP: o bloqueio vale para todas as conversas; só o aviso fica na conversa de origem.
  // Prazo absoluto: timers atrasam em aba em segundo plano, então a contagem sempre recalcula pelo relógio.
  const [until, setUntil] = useState(0);
  const [left, setLeft] = useState(0);
  useEffect(() => {
    if (!until) return;
    const tick = () => {
      const s = secsLeft(until);
      setLeft(s);
      if (!s) setUntil(0); // o cleanup para o intervalo
    };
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
    let gen = 0;
    const outdated = () => !!cid && generation.current.get(cid) !== gen;
    try {
      if (!cid) {
        cid = (await createConversation()).id;
        created = true;
      }
      gen = bump(cid);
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
      // Conversa apagada durante o stream: não volta para a lista.
      if (outdated()) return setTurns((t) => without(t, key));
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
      // O servidor pode ter gravado (conexão cortada) ou somado tokens (AI_ERROR): relê sem descartar o que está na tela.
      if (!created && !limited && cid && !outdated()) void refresh(cid, gen);
    } finally {
      cancelAnimationFrame(frame);
    }
  };

  const refresh = async (id: string, gen: number) => {
    try {
      const fresh = await getConversation(id);
      if (generation.current.get(id) !== gen) return;
      setLocal((l) => ({ ...l, [id]: fresh }));
      onRefresh(fresh.conversation);
    } catch {
      setStale((s) => [...s, id]);
    }
  };

  const forget = (id: string) => {
    bump(id);
    setTurns((t) => without(t, id));
    setLocal((l) => without(l, id));
  };

  return { turn: turns[here ?? NEW], sent: here ? local[here] : undefined, said, left, send, forget };
}
