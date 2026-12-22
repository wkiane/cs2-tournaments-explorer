import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render, screen } from '@testing-library/react';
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

const conv = (id: string) => ({ id, title: `Conversa ${id}`, createdAt: '2026-12-21T14:00:00Z', updatedAt: '2026-12-21T14:00:00Z', usage: { inputTokens: 0, outputTokens: 0 } });

beforeEach(() => {
  vi.mocked(svc.listConversations).mockResolvedValue([conv('a'), conv('b')]);
  vi.mocked(svc.getConversation).mockImplementation((id) => Promise.resolve({ conversation: conv(id), messages: [] }));
  vi.mocked(svc.sendMessage).mockRejectedValue(new ApiError(502, 'AI_ERROR', 'x'));
});

const withUsage = (id: string, inputTokens: number, outputTokens: number) => ({ ...conv(id), usage: { inputTokens, outputTokens } });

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

  it('429: contagem regressiva, bloqueia Enviar em qualquer conversa e libera no fim', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'Limite por minuto atingido', 3));
      setup();
      await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'rápido demais{Enter}');
      expect(await screen.findByText(/Tente de novo em 3 s/)).toBeInTheDocument();
      expect(screen.getByText('Limite por minuto atingido')).toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeDisabled();

      // Troca de conversa: aviso some, mas o envio segue bloqueado.
      await userEvent.click(screen.getByRole('link', { name: /Conversa b/ }));
      expect(screen.queryByText(/Tente de novo em/)).not.toBeInTheDocument();
      expect(await screen.findByLabelText('Sua pergunta')).toBeDisabled();

      await act(() => vi.advanceTimersByTimeAsync(3000));
      expect(screen.getByLabelText('Sua pergunta')).toBeEnabled();

      await userEvent.click(screen.getByRole('link', { name: /Conversa a/ }));
      const retry = await screen.findByRole('button', { name: 'Tentar de novo' });
      expect(retry).toBeEnabled();
      vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(502, 'AI_ERROR', 'x'));
      await userEvent.click(retry);
      expect(svc.sendMessage).toHaveBeenLastCalledWith('a', 'rápido demais');
    } finally {
      vi.useRealTimers();
    }
  });

  it('429 sem Retry-After usa 60 s (1 min)', async () => {
    vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'x'));
    setup();
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'oi{Enter}');
    expect(await screen.findByText(/Tente de novo em 1 min/)).toBeInTheDocument();
  });

  it('429 longo aparece em horas e minutos', async () => {
    vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'x', 5400));
    setup();
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'oi{Enter}');
    expect(await screen.findByText(/Tente de novo em 1 h 30 min/)).toBeInTheDocument();
  });

  it('503 RATE_LIMIT_UNAVAILABLE tem mensagem própria e mantém o retry habilitado', async () => {
    vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(503, 'RATE_LIMIT_UNAVAILABLE', 'x'));
    setup();
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'oi{Enter}');
    expect(await screen.findByText('Chat temporariamente indisponível, tente mais tarde')).toBeInTheDocument();
    expect(screen.queryByText(/chave do LLM/)).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeEnabled();
  });

  it('aba em segundo plano: um único tick após 60 s libera', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'x', 60));
      setup();
      await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'oi{Enter}');
      expect(await screen.findByText(/Tente de novo em 1 min/)).toBeInTheDocument();
      // Relógio salta 60 s sem os ticks intermediários; o próximo tick deve recalcular pelo relógio.
      vi.setSystemTime(Date.now() + 60_000);
      await act(() => vi.advanceTimersByTimeAsync(1000));
      expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeEnabled();
    } finally {
      vi.useRealTimers();
    }
  });

  it('429 em chat novo apaga a conversa vazia recém-criada', async () => {
    vi.mocked(svc.createConversation).mockResolvedValue(conv('n'));
    vi.mocked(svc.deleteConversation).mockResolvedValue(undefined);
    vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'x', 5));
    render(
      <MemoryRouter initialEntries={['/chat']}>
        <Routes>
          <Route path="/chat" element={<ChatPage />} />
        </Routes>
      </MemoryRouter>,
    );
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'oi{Enter}');
    expect(await screen.findByText(/Tente de novo em 5 s/)).toBeInTheDocument();
    expect(svc.deleteConversation).toHaveBeenCalledWith('n');
  });

  it('mostra o uso ao abrir pela URL uma conversa fora da lista', async () => {
    vi.mocked(svc.listConversations).mockResolvedValue([]);
    vi.mocked(svc.getConversation).mockResolvedValue({ conversation: withUsage('a', 3223, 134), messages: [] });
    setup();
    expect(await screen.findByText('3.357 tokens · 3.223 de entrada · 134 de saída')).toBeInTheDocument();
  });

  it('total 0 não mostra uso na conversa nem na sidebar', async () => {
    setup();
    expect(await screen.findByRole('link', { name: /Conversa a/ })).toBeInTheDocument();
    expect(await screen.findByLabelText('Sua pergunta')).toBeEnabled();
    expect(screen.queryByText(/token/)).not.toBeInTheDocument();
  });

  it('atualiza conversa e sidebar depois de enviar', async () => {
    vi.mocked(svc.sendMessage).mockResolvedValue({ conversation: withUsage('a', 3223, 134), messages: [] });
    setup();
    await userEvent.type(await screen.findByLabelText('Sua pergunta'), 'oi{Enter}');
    expect(await screen.findByText('3.357 tokens · 3.223 de entrada · 134 de saída')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Conversa a.*3,4\smil tokens/ })).toBeInTheDocument();
    expect(svc.getConversation).toHaveBeenCalledTimes(1);
  });
});
