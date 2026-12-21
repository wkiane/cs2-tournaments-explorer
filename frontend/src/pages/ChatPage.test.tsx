import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import ChatPage from './ChatPage';
import { ApiError } from '../services/api';
import * as svc from '../services/chatService';

vi.mock('../services/chatService', () => ({
  MAX_CHARS: 2000,
  listConversations: vi.fn(),
  createConversation: vi.fn(),
  getConversation: vi.fn(),
  deleteConversation: vi.fn(),
  sendMessage: vi.fn(),
}));

const conv = (id: string) => ({ id, title: `Conversa ${id}`, createdAt: '2026-12-21T14:00:00Z', updatedAt: '2026-12-21T14:00:00Z' });

beforeEach(() => {
  vi.mocked(svc.listConversations).mockResolvedValue([conv('a'), conv('b')]);
  vi.mocked(svc.getConversation).mockImplementation((id) => Promise.resolve({ conversation: conv(id), messages: [] }));
  vi.mocked(svc.sendMessage).mockRejectedValue(new ApiError(502, 'AI_ERROR', 'x'));
});

const setup = () =>
  render(
    <MemoryRouter initialEntries={['/chat/a']}>
      <Routes>
        <Route path="/chat/:id" element={<ChatPage />} />
        <Route path="/chat" element={<ChatPage />} />
      </Routes>
    </MemoryRouter>,
  );

describe('ChatPage', () => {
  it('falha em A não aparece em B nem regrava a pergunta lá', async () => {
    setup();
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'pergunta de A{Enter}');
    expect(await screen.findByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument();

    await userEvent.click(screen.getByRole('link', { name: /Conversa b/ }));
    expect(await screen.findByLabelText('Sua pergunta')).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Tentar de novo' })).not.toBeInTheDocument();
    expect(svc.sendMessage).toHaveBeenCalledTimes(1);
    expect(svc.sendMessage).toHaveBeenCalledWith('a', 'pergunta de A');
  });

  it('envio pendente em A não bloqueia nem aparece em B', async () => {
    vi.mocked(svc.sendMessage).mockReturnValue(new Promise(() => undefined));
    setup();
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'pendente{Enter}');
    expect(await screen.findByText('Consultando os dados…')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('link', { name: /Conversa b/ }));
    expect(await screen.findByLabelText('Sua pergunta')).toBeEnabled();
    expect(screen.queryByText('Consultando os dados…')).not.toBeInTheDocument();
    expect(screen.queryByText('pendente')).not.toBeInTheDocument();
  });
});
