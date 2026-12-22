import { beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest';
import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link, MemoryRouter, Route, Routes } from 'react-router-dom';
import ChatPage from './ChatPage';
import { ApiError, StreamError } from '../services/api';
import * as svc from '../services/chatService';
import type { StreamHandlers } from '../services/chatService';
import type { ChatMessage } from '../types/chat';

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
    expect(svc.sendMessage).toHaveBeenCalledWith('a', 'pergunta de A', expect.anything());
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
      expect(svc.sendMessage).toHaveBeenLastCalledWith('a', 'rápido demais', expect.anything());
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

  const msg = (id: number, role: 'user' | 'assistant', content: string): ChatMessage => ({ id, role, content, toolCalls: [], createdAt: '2026-12-21T14:00:00Z' });

  /** Cada envio fica pendente; o teste emite os eventos na mão. */
  const control = () => {
    const calls: Record<string, { on: StreamHandlers; done: (answer: string) => void; fail: (e: unknown) => void }> = {};
    vi.mocked(svc.sendMessage).mockImplementation(
      (id, content, on = {}) =>
        new Promise((resolve, reject) => {
          calls[id] = { on, done: (answer) => resolve({ conversation: conv(id), messages: [msg(1, 'user', content), msg(2, 'assistant', answer)] }), fail: reject };
        }),
    );
    return calls;
  };
  const ask = async (text: string) => {
    await waitFor(() => expect(screen.getByLabelText('Sua pergunta')).toBeEnabled());
    await userEvent.type(screen.getByLabelText('Sua pergunta'), `${text}{Enter}`);
  };
  const go = (name: RegExp) => userEvent.click(screen.getByRole('link', { name }));

  it('tool descarta o rascunho, delta cresce e done substitui sem duplicar', async () => {
    const calls = control();
    setup();
    await ask('quem ganhou?');
    expect(screen.getByRole('status')).toHaveTextContent('Consultando os dados…');
    expect(screen.getByRole('status')).not.toHaveClass('sr-only');

    act(() => calls.a.on.onDelta?.('rascunho'));
    expect(await screen.findByText('rascunho')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveClass('sr-only');

    act(() => calls.a.on.onTool?.({ name: 'search_matches', input: {} }));
    expect(screen.queryByText('rascunho')).not.toBeInTheDocument();
    expect(screen.getByText('search_matches')).toBeInTheDocument();
    expect(screen.getByRole('status')).not.toHaveClass('sr-only');

    act(() => calls.a.on.onDelta?.('A **FUR'));
    act(() => calls.a.on.onDelta?.('IA**'));
    expect((await screen.findByText('FURIA')).tagName).toBe('STRONG');
    // A espera é anunciada uma vez e os pedaços não entram em região viva.
    expect(screen.getByRole('status').textContent).toBe('Consultando os dados…');
    expect(screen.getByText('FURIA').closest('[aria-live]')).toBeNull();

    await act(async () => calls.a.done('A **FURIA** venceu'));
    expect(screen.getAllByText('quem ganhou?')).toHaveLength(1);
    expect(screen.getAllByText('FURIA')).toHaveLength(1);
    expect(screen.getByRole('status').textContent).toBe('Resposta: A FURIA venceu');
    expect(screen.getByLabelText('Sua pergunta')).toBeEnabled();
  });

  it.each([
    [new ApiError(502, 'AI_ERROR', 'x'), 'O modelo falhou, tente de novo'],
    [new ApiError(404, 'CONVERSATION_NOT_FOUND', 'x'), 'Esta conversa não existe mais'],
    [new StreamError(500, 'INTERNAL_ERROR', 'x'), 'A resposta não pôde ser salva, tente de novo'],
    [new ApiError(500, 'INTERNAL_ERROR', 'x'), 'O servidor falhou, tente de novo'],
    [new ApiError(200, 'STREAM_CUT', 'x'), /A conexão caiu antes do fim/],
    [new ApiError(201, 'NOT_STREAM', 'x'), /formato antigo/],
  ])('falha no meio (%s): o parcial some e sobra o aviso', async (error, text) => {
    const calls = control();
    setup();
    await ask('oi');
    act(() => calls.a.on.onDelta?.('parcial'));
    expect(await screen.findByText('parcial')).toBeInTheDocument();
    await act(async () => calls.a.fail(error));
    expect(screen.getByRole('alert')).toHaveTextContent(text);
    expect(screen.queryByText('parcial')).not.toBeInTheDocument();
    expect(screen.queryByText('Consultando os dados…')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeEnabled();
  });

  it('dois envios simultâneos não se misturam, mesmo terminando fora de ordem', async () => {
    const calls = control();
    setup();
    await ask('de A');
    act(() => calls.a.on.onDelta?.('parcial de A'));
    await go(/Conversa b/);
    await ask('de B');
    act(() => calls.b.on.onDelta?.('parcial de B'));
    expect(await screen.findByText('parcial de B')).toBeInTheDocument();
    expect(screen.queryByText('parcial de A')).not.toBeInTheDocument();

    await go(/Conversa a/);
    expect(await screen.findByText('parcial de A')).toBeInTheDocument();
    expect(screen.queryByText('parcial de B')).not.toBeInTheDocument();

    await act(async () => calls.b.done('final de B'));
    expect(screen.getByText('parcial de A')).toBeInTheDocument();
    expect(screen.queryByText('final de B')).not.toBeInTheDocument();
    await act(async () => calls.a.done('final de A'));
    expect(screen.getByText('final de A')).toBeInTheDocument();

    await go(/Conversa b/);
    expect(await screen.findByText('final de B')).toBeInTheDocument();
    expect(screen.queryByText('final de A')).not.toBeInTheDocument();
  });

  const newChat = () => {
    vi.mocked(svc.createConversation).mockResolvedValue(conv('n'));
    vi.mocked(svc.deleteConversation).mockReset().mockResolvedValue(undefined);
    render(
      <MemoryRouter initialEntries={['/chat']}>
        <Routes>
          <Route path="/chat/:id?" element={<ChatPage />} />
        </Routes>
      </MemoryRouter>,
    );
  };

  it.each([
    [new ApiError(502, 'AI_ERROR', 'x'), 1],
    [new ApiError(500, 'INTERNAL_ERROR', 'x'), 1],
    [new ApiError(200, 'STREAM_CUT', 'x'), 0],
    [new ApiError(201, 'NOT_STREAM', 'x'), 0],
  ])('chat novo com falha (%s) apaga a conversa vazia só quando nada foi gravado', async (error, deletes) => {
    const calls = control();
    newChat();
    await ask('oi');
    await act(async () => calls.n.fail(error));
    expect(svc.deleteConversation).toHaveBeenCalledTimes(deletes);
  });

  it('não navega para a conversa criada se o usuário já saiu da tela nova', async () => {
    const calls = control();
    newChat();
    await ask('nova');
    await go(/Conversa b/);
    await act(async () => calls.n.done('resposta nova'));
    expect(screen.queryByText('resposta nova')).not.toBeInTheDocument();
  });

  /**
   * Finge uma janela de 768px com a lateral muito mais alta que a conversa (página de 3000px).
   * `end` é onde a coluna da conversa termina; devolve o espião da rolagem.
   */
  const fakeScroll = (end = 900) => {
    const scrolled = vi.fn();
    Object.defineProperty(document.documentElement, 'scrollTop', { configurable: true, get: () => 0, set: scrolled });
    Object.defineProperty(document.documentElement, 'scrollHeight', { configurable: true, get: () => 3000 });
    const rect = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
      // Só a coluna da conversa (a que contém o campo de texto) tem tamanho.
      return { bottom: this.querySelector(':scope > form') ? end : 0 } as DOMRect;
    });
    onTestFinished(() => {
      Reflect.deleteProperty(document.documentElement, 'scrollTop');
      Reflect.deleteProperty(document.documentElement, 'scrollHeight');
      rect.mockRestore();
    });
    return scrolled;
  };

  it('acompanha o fim da conversa, não o da página, quando a lateral é mais alta', async () => {
    const calls = control();
    const scrolled = fakeScroll(830);
    setup();
    await ask('oi');
    scrolled.mockClear();
    act(() => calls.a.on.onDelta?.('texto'));
    await waitFor(() => expect(scrolled).toHaveBeenLastCalledWith(830 - 768));
  });

  it('não rola quando a conversa termina antes do fim da janela', async () => {
    const calls = control();
    const scrolled = fakeScroll(500);
    setup();
    await ask('oi');
    act(() => calls.a.on.onTool?.({ name: 'list_events', input: {} }));
    expect(scrolled).not.toHaveBeenCalled();
  });

  it('só rola quando o conteúdo do chat muda', async () => {
    const calls = control();
    const scrolled = fakeScroll(830);
    setup();
    await ask('oi');
    scrolled.mockClear();
    act(() => calls.a.on.onTool?.({ name: 'list_events', input: {} }));
    expect(scrolled).toHaveBeenCalled();

    await act(async () => calls.a.fail(new ApiError(429, 'RATE_LIMITED', 'x', 30)));
    scrolled.mockClear();
    await userEvent.click(screen.getByRole('button', { name: 'Conversas' }));
    await go(/Conversa b/);
    await go(/Conversa a/);
    expect(scrolled).not.toHaveBeenCalled();
  });

  it('depois do done, abrir o painel não rola e a resposta não é anunciada de novo', async () => {
    const calls = control();
    const scrolled = fakeScroll(830);
    setup();
    await ask('oi');
    await act(async () => calls.a.done('pronto'));
    expect(screen.getByRole('status').textContent).toBe('Resposta: pronto');
    scrolled.mockClear();
    await userEvent.click(screen.getByRole('button', { name: 'Conversas' }));
    await go(/Conversa b/);
    await go(/Conversa a/);
    expect(screen.getByRole('status').textContent).toBe('');
    expect(scrolled).not.toHaveBeenCalled();
  });

  it('sair do chat durante uma conversa nova não puxa o usuário de volta', async () => {
    const calls = control();
    vi.mocked(svc.createConversation).mockResolvedValue(conv('n'));
    render(
      <MemoryRouter initialEntries={['/chat']}>
        <Link to="/matches">sair</Link>
        <Routes>
          <Route path="/chat/:id?" element={<ChatPage />} />
          <Route path="/matches" element={<p>partidas</p>} />
        </Routes>
      </MemoryRouter>,
    );
    await ask('nova');
    await go(/sair/);
    await act(async () => calls.n.done('resposta'));
    expect(screen.getByText('partidas')).toBeInTheDocument();
  });

  it('depois de AI_ERROR relê a conversa sem "Carregando…" e mantém o aviso', async () => {
    const calls = control();
    setup();
    await ask('oi');
    let release: (() => void) | undefined;
    vi.mocked(svc.getConversation).mockImplementation(
      () => new Promise((resolve) => (release = () => resolve({ conversation: withUsage('a', 100, 20), messages: [] }))),
    );
    await act(async () => calls.a.fail(new StreamError(502, 'AI_ERROR', 'x')));
    expect(screen.queryByText('Carregando…')).not.toBeInTheDocument();
    await act(async () => release?.());
    expect(screen.getByText('120 tokens · 100 de entrada · 20 de saída')).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent('O modelo falhou');
  });

  it('se a releitura falhar, o cache sai ao trocar de conversa', async () => {
    const calls = control();
    setup();
    await ask('um');
    await act(async () => calls.a.done('primeira'));
    await ask('dois');
    vi.mocked(svc.getConversation).mockRejectedValueOnce(new TypeError('offline'));
    await act(async () => calls.a.fail(new ApiError(200, 'STREAM_CUT', 'x')));
    expect(screen.getByText('primeira')).toBeInTheDocument();

    vi.mocked(svc.getConversation).mockImplementation((id) =>
      Promise.resolve({ conversation: conv(id), messages: id === 'a' ? [msg(9, 'assistant', 'do servidor')] : [] }),
    );
    await go(/Conversa b/);
    await go(/Conversa a/);
    expect(await screen.findByText('do servidor')).toBeInTheDocument();
  });

  it('chat novo apagado por erro não é relido', async () => {
    const calls = control();
    newChat();
    await ask('oi');
    vi.mocked(svc.getConversation).mockClear();
    await act(async () => calls.n.fail(new StreamError(502, 'AI_ERROR', 'x')));
    expect(svc.getConversation).not.toHaveBeenCalled();
  });

  it('conversa apagada durante o stream não volta para a lista', async () => {
    const calls = control();
    vi.mocked(svc.deleteConversation).mockResolvedValue(undefined);
    setup();
    await ask('oi');
    await userEvent.click(screen.getByRole('button', { name: 'Apagar conversa Conversa a' }));
    await userEvent.click(screen.getByRole('button', { name: 'Apagar' }));
    await waitFor(() => expect(screen.queryByRole('link', { name: /Conversa a/ })).not.toBeInTheDocument());
    await act(async () => calls.a.done('tarde demais'));
    expect(screen.queryByRole('link', { name: /Conversa a/ })).not.toBeInTheDocument();
  });

  it('o intervalo do 429 para quando a contagem zera', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const clear = vi.spyOn(window, 'clearInterval');
    try {
      vi.mocked(svc.sendMessage).mockRejectedValueOnce(new ApiError(429, 'RATE_LIMITED', 'x', 2));
      setup();
      await ask('oi');
      expect(await screen.findByText(/Tente de novo em 2 s/)).toBeInTheDocument();
      clear.mockClear();
      await act(() => vi.advanceTimersByTimeAsync(2500));
      expect(clear).toHaveBeenCalled();
    } finally {
      clear.mockRestore();
      vi.useRealTimers();
    }
  });

  const box = () => screen.getByLabelText('Sua pergunta');

  it('rascunho da tela nova não vaza para outra conversa e é enviado em uma conversa nova', async () => {
    const calls = control();
    newChat();
    await userEvent.type(box(), 'quais mapas?');
    await go(/Conversa b/);
    await waitFor(() => expect(box()).toBeEnabled());
    expect(box()).toHaveValue('');
    await go(/Nova conversa/);
    expect(box()).toHaveValue('quais mapas?');
    await userEvent.type(box(), '{Enter}');
    expect(svc.sendMessage).toHaveBeenCalledTimes(1);
    expect(svc.sendMessage).toHaveBeenCalledWith('n', 'quais mapas?', expect.anything());

    // A tela nova vira /chat/n: o texto enviado não reaparece em nenhuma das duas.
    await act(async () => calls.n.done('Mirage e Nuke'));
    expect(screen.getByText('Mirage e Nuke')).toBeInTheDocument();
    expect(box()).toHaveValue('');
    await go(/Nova conversa/);
    expect(box()).toHaveValue('');
  });

  it('cada conversa tem o seu rascunho e enviar limpa só o dela', async () => {
    control();
    setup();
    await waitFor(() => expect(box()).toBeEnabled());
    await userEvent.type(box(), 'rascunho de A');
    await go(/Conversa b/);
    await waitFor(() => expect(box()).toBeEnabled());
    expect(box()).toHaveValue('');
    await userEvent.type(box(), 'rascunho de B');
    await go(/Conversa a/);
    await waitFor(() => expect(box()).toHaveValue('rascunho de A'));
    await userEvent.type(box(), '{Enter}');
    expect(box()).toHaveValue('');
    await go(/Conversa b/);
    await waitFor(() => expect(box()).toHaveValue('rascunho de B'));
  });

  it('apagar a conversa descarta o rascunho dela', async () => {
    vi.mocked(svc.deleteConversation).mockResolvedValue(undefined);
    render(
      <MemoryRouter initialEntries={['/chat/a']}>
        <Link to="/chat/a">url de a</Link>
        <Routes>
          <Route path="/chat/:id?" element={<ChatPage />} />
        </Routes>
      </MemoryRouter>,
    );
    await waitFor(() => expect(box()).toBeEnabled());
    await userEvent.type(box(), 'vai sumir');
    await userEvent.click(await screen.findByRole('button', { name: 'Apagar conversa Conversa a' }));
    await userEvent.click(screen.getByRole('button', { name: 'Apagar' }));
    await waitFor(() => expect(screen.queryByRole('link', { name: /Conversa a/ })).not.toBeInTheDocument());
    await go(/url de a/);
    await waitFor(() => expect(box()).toBeEnabled());
    expect(box()).toHaveValue('');
  });
});
