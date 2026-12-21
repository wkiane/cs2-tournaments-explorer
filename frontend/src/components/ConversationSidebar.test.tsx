import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import ConversationSidebar from './ConversationSidebar';
import type { ConversationList } from './ConversationSidebar';

const items = [
  { id: 'a', title: 'Final do major', createdAt: '2026-12-20T10:00:00Z', updatedAt: '2026-12-20T10:00:00Z' },
  { id: 'b', title: 'FURIA no evento', createdAt: '2026-12-19T10:00:00Z', updatedAt: '2026-12-19T10:00:00Z' },
];

const setup = (list: ConversationList, onDelete = vi.fn().mockResolvedValue(undefined), onRetry = vi.fn()) => {
  render(
    <MemoryRouter>
      <ConversationSidebar list={list} activeId="b" onOpen={vi.fn()} onDelete={onDelete} onRetry={onRetry} />
    </MemoryRouter>,
  );
  return { onDelete, onRetry };
};

describe('ConversationSidebar', () => {
  it('lista conversas e marca a ativa', () => {
    setup({ status: 'ok', items });
    expect(screen.getByRole('link', { name: /Final do major/ })).toHaveAttribute('href', '/chat/a');
    expect(screen.getByRole('link', { name: /FURIA no evento/ })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Nova conversa' })).toHaveAttribute('href', '/chat');
  });

  it('apagar pede confirmação e só então chama onDelete', async () => {
    const { onDelete } = setup({ status: 'ok', items });
    await userEvent.click(screen.getByRole('button', { name: 'Apagar conversa Final do major' }));
    expect(onDelete).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: 'Apagar' }));
    expect(onDelete).toHaveBeenCalledWith('a');
  });

  it('cancelar não apaga', async () => {
    const { onDelete } = setup({ status: 'ok', items });
    await userEvent.click(screen.getByRole('button', { name: 'Apagar conversa Final do major' }));
    await userEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(onDelete).not.toHaveBeenCalled();
    expect(screen.getByRole('link', { name: /Final do major/ })).toBeInTheDocument();
  });

  it('mostra vazio', async () => {
    setup({ status: 'ok', items: [] });
    expect(screen.getByText('Nenhuma conversa salva ainda')).toBeInTheDocument();
  });

  it('erro oferece tentar de novo', async () => {
    const { onRetry } = setup({ status: 'error', items: [] });
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
    expect(onRetry).toHaveBeenCalled();
  });
});
