import { useState } from 'react';
import { Link } from 'react-router-dom';
import type { ConversationSummary } from '../types/chat';
import { formatShort, formatTokensShort } from '../utils/format';

type ConversationItemProps = {
  conversation: ConversationSummary;
  active: boolean;
  onOpen: () => void;
  onDelete: (id: string) => Promise<void>;
};

const btn = 'px-2 py-1 focus-visible:outline-2 focus-visible:outline-gold';

export default function ConversationItem({ conversation, active, onOpen, onDelete }: ConversationItemProps) {
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const tokens = conversation.usage.inputTokens + conversation.usage.outputTokens;

  const remove = async () => {
    setBusy(true);
    setFailed(false);
    try {
      await onDelete(conversation.id);
    } catch {
      setFailed(true);
      setBusy(false);
    }
  };

  return (
    <li className={`border-l-2 ${active ? 'border-gold bg-panel' : 'border-transparent hover:bg-panel/60'}`}>
      {confirming ? (
        <div className="flex flex-col gap-2 px-3 py-2 text-sm">
          <p>Apagar “{conversation.title}”?</p>
          {failed && <p role="alert" className="text-red-300">Não foi possível apagar</p>}
          <div className="flex gap-2">
            <button type="button" disabled={busy} onClick={() => void remove()} className={`${btn} bg-red-300 font-bold text-ink disabled:opacity-40`}>
              Apagar
            </button>
            <button type="button" disabled={busy} onClick={() => setConfirming(false)} className={`${btn} border border-line text-mist hover:text-white`}>
              Cancelar
            </button>
          </div>
        </div>
      ) : (
        <div className="flex items-start">
          <Link
            to={`/chat/${conversation.id}`}
            onClick={onOpen}
            aria-current={active ? 'page' : undefined}
            className="flex min-w-0 flex-1 flex-col px-3 py-2 focus-visible:outline-2 focus-visible:outline-gold"
          >
            <span className={`truncate ${active ? 'text-white' : 'text-paper'}`}>{conversation.title}</span>
            <span className="text-xs text-mist">
              {formatShort(conversation.updatedAt)}
              {tokens > 0 && ` · ${formatTokensShort(tokens)}`}
            </span>
          </Link>
          <button
            type="button"
            aria-label={`Apagar conversa ${conversation.title}`}
            onClick={() => setConfirming(true)}
            className="m-1 px-2 py-1 text-mist hover:text-red-300 focus-visible:outline-2 focus-visible:outline-gold"
          >
            ✕
          </button>
        </div>
      )}
    </li>
  );
}
