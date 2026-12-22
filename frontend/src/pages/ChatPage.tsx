import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import ChatInput from '../components/ChatInput';
import ConversationSidebar from '../components/ConversationSidebar';
import type { ConversationList } from '../components/ConversationSidebar';
import MessageBubble from '../components/MessageBubble';
import StateMessage from '../components/StateMessage';
import UsageLine from '../components/UsageLine';
import { useChatTurns } from '../hooks/useChatTurns';
import { useFollowBottom } from '../hooks/useFollowBottom';
import { useResource } from '../hooks/useResource';
import { plainText } from '../utils/plainText';
import { waitText } from '../utils/waitText';
import { ApiError } from '../services/api';
import { deleteConversation, getConversation, listConversations } from '../services/chatService';
import type { ConversationSummary } from '../types/chat';

const SUGGESTIONS = ['Quanto foi a final do major?', 'Quem foi campeão?', 'Como foi a FURIA no evento?'];

const upsert = (items: ConversationSummary[], c: ConversationSummary) => [c, ...items.filter((x) => x.id !== c.id)];

export default function ChatPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [list, setList] = useState<ConversationList>({ status: 'loading', items: [] });
  const [reload, setReload] = useState(0);
  const [panelOpen, setPanelOpen] = useState(false);
  const here = id ?? null;
  // Texto não enviado, por conversa ('' = tela nova). Fica aqui porque o ChatInput sai da tela em erro ou 404.
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const draftKey = id ?? '';
  const setDraft = (text: string) => setDrafts((d) => ({ ...d, [draftKey]: text }));
  const idRef = useRef<string | null | undefined>(here);
  useEffect(() => {
    idRef.current = here;
    // Desmontada (saiu do chat): o `done` de uma conversa nova não puxa o usuário de volta.
    return () => {
      idRef.current = undefined;
    };
  }, [here]);
  const { turn, sent, said, left, send: ask, forget } = useChatTurns(here, (c) =>
    setList((l) => ({ ...l, items: l.items.map((x) => (x.id === c.id ? c : x)) })),
  );
  const blocked = left > 0;
  const busy = !!turn && !turn.failed;
  const failed = turn?.failed;
  const answer = said && said.key === here ? said : null;
  const column = useRef<HTMLDivElement>(null);
  const follow = useFollowBottom(column, here, turn, answer);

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
  const mine = sent?.messages ?? null;
  const messages = mine ?? loaded.data?.messages ?? [];
  const conversation = sent?.conversation ?? loaded.data?.conversation;
  const loading = !!id && !mine && loaded.loading;
  const notFound = !mine && loaded.error instanceof ApiError && loaded.error.status === 404;
  const loadError = !mine && !!loaded.error && !notFound;

  const send = (text: string) => {
    follow();
    void ask(text, messages, ({ conversation }, created) => {
      setList((l) => ({ status: 'ok', items: upsert(l.items, conversation) }));
      if (created && idRef.current === here) navigate(`/chat/${conversation.id}`, { replace: true });
    });
  };

  const remove = async (target: string) => {
    try {
      await deleteConversation(target);
    } catch (e) {
      if (!(e instanceof ApiError && e.status === 404)) throw e;
    }
    forget(target);
    setDrafts((d) => ({ ...d, [target]: '' }));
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

        {/* self-start: sem esticar até a altura da lateral. pb-8 -mb-8: o fim medido inclui o respiro do <main>. */}
        <div ref={column} className="-mb-8 flex min-w-0 flex-col gap-6 self-start pb-8">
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
                <div className="flex flex-col gap-4">
                  {messages.map((m) => (
                    <MessageBubble key={m.id} message={m} toolCalls={m.toolCalls} />
                  ))}
                  {busy && (
                    <>
                      <MessageBubble message={{ role: 'user', content: turn.text }} />
                      <MessageBubble message={{ role: 'assistant', content: turn.draft }} toolCalls={turn.tools} />
                    </>
                  )}
                </div>
              )}

              {/* Sempre montado: o leitor de tela ouve a espera e a resposta final uma vez, não cada pedaço. */}
              <p role="status" className={busy && !turn.draft ? 'text-mist motion-safe:animate-pulse' : 'sr-only'}>
                {busy ? 'Consultando os dados…' : answer && `Resposta: ${plainText(answer.text)}`}
              </p>
              {failed && (
                <div role="alert" className="flex flex-col gap-3 border border-red-400/50 p-4 text-red-300">
                  {blocked && failed.limited ? (
                    <>
                      <span>Muitas perguntas seguidas. Tente de novo em {waitText(left)}</span>
                      <span className="text-mist">{failed.message}</span>
                    </>
                  ) : (
                    <span>{failed.message}</span>
                  )}
                  <q className="line-clamp-2 text-mist">{turn.text}</q>
                  <button
                    type="button"
                    disabled={blocked || loading}
                    onClick={() => send(turn.text)}
                    className="self-start border border-red-300 px-3 py-1 hover:bg-red-300 hover:text-ink focus-visible:outline-2 focus-visible:outline-white disabled:opacity-40"
                  >
                    Tentar de novo
                  </button>
                </div>
              )}

              <ChatInput text={drafts[draftKey] ?? ''} onChange={setDraft} disabled={busy || loading || blocked} onSend={send} />
            </>
          )}
        </div>
      </div>
    </section>
  );
}
