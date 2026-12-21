import { Link } from 'react-router-dom';
import type { ConversationSummary } from '../types/chat';
import ConversationItem from './ConversationItem';
import StateMessage from './StateMessage';

export type ConversationList = { status: 'loading' | 'error' | 'ok'; items: ConversationSummary[] };

type ConversationSidebarProps = {
  list: ConversationList;
  activeId: string | undefined;
  onOpen: () => void;
  onDelete: (id: string) => Promise<void>;
  onRetry: () => void;
};

export default function ConversationSidebar({ list, activeId, onOpen, onDelete, onRetry }: ConversationSidebarProps) {
  return (
    <nav aria-label="Conversas" className="flex flex-col gap-3">
      <Link
        to="/chat"
        onClick={onOpen}
        className="bg-gold px-4 py-2 text-center font-display text-lg font-bold text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
      >
        Nova conversa
      </Link>
      {list.status === 'loading' && <StateMessage kind="loading">Carregando…</StateMessage>}
      {list.status === 'error' && (
        <div className="flex flex-col items-center gap-2">
          <StateMessage kind="error">Não foi possível carregar as conversas</StateMessage>
          <button type="button" onClick={onRetry} className="border border-line px-3 py-1 text-mist hover:text-white focus-visible:outline-2 focus-visible:outline-gold">
            Tentar de novo
          </button>
        </div>
      )}
      {list.status === 'ok' && list.items.length === 0 && <StateMessage kind="empty">Nenhuma conversa salva ainda</StateMessage>}
      {list.status === 'ok' && list.items.length > 0 && (
        <ul className="flex flex-col">
          {list.items.map((c) => (
            <ConversationItem key={c.id} conversation={c} active={c.id === activeId} onOpen={onOpen} onDelete={onDelete} />
          ))}
        </ul>
      )}
    </nav>
  );
}
