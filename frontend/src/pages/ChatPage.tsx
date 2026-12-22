import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import ChatInput from '../components/ChatInput';
import ConversationSidebar from '../components/ConversationSidebar';
import type { ConversationList } from '../components/ConversationSidebar';
import MessageBubble from '../components/MessageBubble';
import StateMessage from '../components/StateMessage';
import UsageLine from '../components/UsageLine';
import { useResource } from '../hooks/useResource';
import { waitText } from '../utils/waitText';
import { ApiError } from '../services/api';
import { createConversation, deleteConversation, getConversation, listConversations, sendMessage } from '../services/chatService';
import type { ChatMessage, ConversationSummary } from '../types/chat';

const SUGGESTIONS = ['Quanto foi a final do major?', 'Quem foi campeão?', 'Como foi a FURIA no evento?'];

const DEFAULT_WAIT = 60;

// Fora do componente: a regra de pureza do React não aceita Date.now no corpo dele.
const deadline = (secs: number) => Date.now() + secs * 1000;
const secsLeft = (until: number) => Math.max(0, Math.ceil((until - Date.now()) / 1000));

function errorText(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.code === 'RATE_LIMIT_UNAVAILABLE') return 'Chat temporariamente indisponível, tente mais tarde';
    if (e.status === 429) return e.message;
    if (e.status === 503) return 'Chat indisponível: chave do LLM não configurada';
    if (e.status === 502) return 'O modelo falhou, tente de novo';
    if (e.status === 404) return 'Esta conversa não existe mais';
    return 'Não foi possível enviar a pergunta. Confira o texto e tente de novo';
  }
  return 'Sem conexão com a API';
}

const upsert = (items: ConversationSummary[], c: ConversationSummary) => [c, ...items.filter((x) => x.id !== c.id)];

export default function ChatPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [list, setList] = useState<ConversationList>({ status: 'loading', items: [] });
  const [reload, setReload] = useState(0);
  const [panelOpen, setPanelOpen] = useState(false);
  // Conversa e mensagens em memória (após enviar), para não rebuscar ao navegar de /chat para /chat/:id.
  const [local, setLocal] = useState<{ conversation: ConversationSummary; messages: ChatMessage[] } | null>(null);
  // convId = conversa de origem do envio (null = tela nova); só aparece nela.
  const [pending, setPending] = useState<{ convId: string | null; text: string } | null>(null);
  const [failedAll, setFailedAll] = useState<{ convId: string | null; text: string; message: string } | null>(null);
  // O limite é por IP: o bloqueio vale para todas as conversas; só o aviso fica na conversa de origem.
  // Prazo absoluto: timers atrasam em aba em segundo plano, então a contagem sempre recalcula pelo relógio.
  const [until, setUntil] = useState(0);
  const [left, setLeft] = useState(0);
  const blocked = left > 0;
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
  const here = id ?? null;
  const idRef = useRef(here);
  useEffect(() => {
    idRef.current = here;
  }, [here]);
  const asking = pending?.convId === here ? pending.text : null;
  const failed = failedAll?.convId === here ? failedAll : null;

  useEffect(() => {
    let live = true;
    listConversations().then(
      (items) => live && setList({ status: 'ok', items }),
      () => live && setList({ status: 'error', items: [] }),
    );
    return () => {
      live = false;
    };
  }, [reload]);

  const loaded = useResource(id ?? '', () => (id ? getConversation(id) : Promise.resolve(null)));
  const sent = local && local.conversation.id === id ? local : null;
  const mine = sent?.messages ?? null;
  const messages = mine ?? loaded.data?.messages ?? [];
  const conversation = sent?.conversation ?? loaded.data?.conversation;
  const loading = !!id && !mine && loaded.loading;
  const notFound = !mine && loaded.error instanceof ApiError && loaded.error.status === 404;
  const loadError = !mine && !!loaded.error && !notFound;
  const busy = asking !== null;

  const send = async (text: string, from: string | null = here) => {
    setPending({ convId: from, text });
    setFailedAll(null);
    setLeft(0);
    setUntil(0);
    let cid = from ?? undefined;
    let created = false;
    try {
      if (!cid) {
        cid = (await createConversation()).id;
        created = true;
      }
      const res = await sendMessage(cid, text);
      setLocal({ conversation: res.conversation, messages: [...messages, ...res.messages] });
      setList((l) => ({ status: 'ok', items: upsert(l.items, res.conversation) }));
      if (created && idRef.current === from) navigate(`/chat/${cid}`, { replace: true });
    } catch (e) {
      if (e instanceof ApiError && e.status === 429) {
        const secs = e.retryAfter ?? DEFAULT_WAIT;
        setLeft(secs);
        setUntil(deadline(secs));
      }
      setFailedAll({ convId: from, text, message: errorText(e) });
      // Só apaga a conversa vazia se o servidor garantiu que não gravou (429/5xx); em rede/timeout pode ter gravado.
      if (created && cid && e instanceof ApiError && (e.status >= 500 || e.status === 429)) void deleteConversation(cid).catch(() => undefined);
    } finally {
      setPending(null);
    }
  };

  const remove = async (target: string) => {
    try {
      await deleteConversation(target);
    } catch (e) {
      if (!(e instanceof ApiError && e.status === 404)) throw e;
    }
    setList((l) => ({ ...l, items: l.items.filter((c) => c.id !== target) }));
    if (target === id) navigate('/chat');
  };

  const retry = () => {
    setList({ status: 'loading', items: [] });
    setReload((n) => n + 1);
  };

  const empty = !id && messages.length === 0 && !busy;

  return (
    <section aria-labelledby="chat-title" className="flex flex-col gap-6">
      <div className="flex items-baseline justify-between gap-4">
        <h1 id="chat-title" className="font-display text-4xl font-extrabold">Pergunte aos dados</h1>
        <button
          type="button"
          aria-expanded={panelOpen}
          aria-controls="conversation-panel"
          onClick={() => setPanelOpen((o) => !o)}
          className="border border-line px-3 py-1 text-mist hover:text-white focus-visible:outline-2 focus-visible:outline-gold lg:hidden"
        >
          Conversas
        </button>
      </div>

      <div className="grid gap-6 lg:grid-cols-[17rem_1fr]">
        <div id="conversation-panel" className={`${panelOpen ? 'block' : 'hidden'} lg:block`}>
          <ConversationSidebar list={list} activeId={id} onOpen={() => setPanelOpen(false)} onDelete={remove} onRetry={retry} />
        </div>

        <div className="flex min-w-0 flex-col gap-6">
          {loading && <StateMessage kind="loading">Carregando…</StateMessage>}
          {notFound && (
            <div role="alert" className="flex flex-col items-start gap-3 border border-dashed border-line p-8">
              <p className="text-mist">Conversa não encontrada. Ela pode ter sido apagada.</p>
              <Link to="/chat" className="border border-gold px-3 py-1.5 text-gold hover:bg-gold hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white">
                Começar uma nova conversa
              </Link>
            </div>
          )}
          {loadError && <StateMessage kind="error">Não foi possível carregar a conversa</StateMessage>}

          {!notFound && !loadError && (
            <>
              {conversation && <UsageLine usage={conversation.usage} />}
              {empty ? (
                <div className="flex flex-col items-start gap-3 border border-dashed border-line p-8">
                  <p className="text-mist">Faça uma pergunta em português sobre os majors de CS2 ou comece por uma sugestão.</p>
                  <ul className="flex flex-wrap gap-2">
                    {SUGGESTIONS.map((s) => (
                      <li key={s}>
                        <button
                          type="button"
                          disabled={blocked}
                          onClick={() => void send(s)}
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
                  {messages.map((m) => (
                    <MessageBubble key={m.id} message={m} toolCalls={m.toolCalls} />
                  ))}
                  {asking && <MessageBubble message={{ role: 'user', content: asking }} />}
                </div>
              )}

              {busy && <p role="status" className="animate-pulse text-mist">Consultando os dados…</p>}
              {failed && (
                <div role="alert" className="flex flex-col gap-3 border border-red-400/50 p-4 text-red-300">
                  {blocked ? (
                    <>
                      <span>Muitas perguntas seguidas. Tente de novo em {waitText(left)}</span>
                      <span className="text-mist">{failed.message}</span>
                    </>
                  ) : (
                    <span>{failed.message}</span>
                  )}
                  <q className="line-clamp-2 text-mist">{failed.text}</q>
                  <button
                    type="button"
                    disabled={blocked}
                    onClick={() => void send(failed.text, failed.convId)}
                    className="self-start border border-red-300 px-3 py-1 hover:bg-red-300 hover:text-ink focus-visible:outline-2 focus-visible:outline-white disabled:opacity-40"
                  >
                    Tentar de novo
                  </button>
                </div>
              )}

              <ChatInput disabled={busy || loading || blocked} onSend={(t) => void send(t)} />
            </>
          )}
        </div>
      </div>
    </section>
  );
}
