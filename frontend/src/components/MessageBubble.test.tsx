import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import MessageBubble from './MessageBubble';

const show = (content: string, role: 'user' | 'assistant' = 'assistant') =>
  render(<MessageBubble message={{ role, content }} />).container;

describe('MessageBubble', () => {
  it('formata negrito, itálico, lista aninhada e tabela', () => {
    const c = show('A FURIA **venceu** *bem*:\n\n- 2x0 vs NIP\n  - Swiss R1\n\n| Equipe | Prêmio |\n|---|---|\n| FURIA | US$ 500.000 |');
    expect(c.querySelector('strong')).toHaveTextContent('venceu');
    expect(c.querySelector('em')).toHaveTextContent('bem');
    expect(c.querySelector('ul ul li')).toHaveTextContent('Swiss R1');
    expect(screen.getByRole('cell', { name: 'US$ 500.000' })).toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Tabela' })).toHaveAttribute('tabindex', '0');
  });

  it('rebaixa os títulos e formata código e citação', () => {
    const c = show('# Um\n\n### Três\n\n`inline`\n\n```\na\nb\n```\n\n> citado');
    expect(screen.getByRole('heading', { level: 3, name: 'Um' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 4, name: 'Três' })).toBeInTheDocument();
    expect(c.querySelector('h1, h2')).toBeNull();
    expect(screen.getByRole('region', { name: 'Código' }).textContent).toBe('a\nb\n');
    expect(c.querySelector('pre br')).toBeNull();
    expect(c.querySelector('blockquote')).toHaveTextContent('citado');
  });

  it('mantém a mensagem do usuário crua', () => {
    const c = show('**oi**\nlinha 2', 'user');
    expect(c.querySelector('strong')).toBeNull();
    expect(c.querySelector('p')?.textContent).toBe('**oi**\nlinha 2');
    expect(c.querySelector('p')).toHaveClass('whitespace-pre-wrap');
  });

  it('preserva a quebra de linha simples em parágrafo e item de lista', () => {
    const c = show('Mirage 13-7\nNuke 13-9\n\n- **Final**\ncontinuação');
    expect(c.querySelector('p br')).not.toBeNull();
    expect(c.querySelector('li br')).not.toBeNull();
  });

  it('não cria elementos a partir de HTML cru', () => {
    const c = show('<img src=x onerror=alert(1)>\n\n<script>alert(1)</script>\n\noi <b onclick="x()">b</b>');
    expect(c.querySelector('img, script, b, [onerror], [onclick]')).toBeNull();
  });

  it('não carrega imagem, só mostra o texto alternativo', () => {
    const c = show('![logo da FURIA](https://evil.example/?q=segredo) ![a][r]\n\n[r]: https://evil.example/x.png');
    expect(c.querySelector('img')).toBeNull();
    expect(c.innerHTML).not.toContain('evil.example');
    expect(c).toHaveTextContent('logo da FURIA');
  });

  it('não deixa link javascript: ou data: clicável', () => {
    const c = show('[um](javascript:alert(1)) [dois](data:text/html,x)');
    expect(c.querySelector('a')).toBeNull();
    expect(c).toHaveTextContent('um dois');
  });

  it('abre link externo em nova aba', () => {
    show('[HLTV](https://www.hltv.org)');
    const link = screen.getByRole('link', { name: 'HLTV' });
    expect(link).toHaveAttribute('href', 'https://www.hltv.org');
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', 'noopener noreferrer');
    expect(link).toHaveAttribute('title', 'https://www.hltv.org');
  });

  it('não transforma destino relativo em link', () => {
    const c = show('[a](www.hltv.org) [b](//x.com) [c](/matches) [d](matches) [e](?q=1) [f](http:x) [g](ircs://x)');
    expect(c.querySelector('a')).toBeNull();
    expect(c).toHaveTextContent('a b c d e f g');
  });

  it('mantém mailto:, esquema em maiúsculas, URL solta e nota de rodapé', () => {
    show('[m](MAILTO:a@b.com) [h](HTTPS://hltv.org) www.hltv.org nota[^1]\n\n[^1]: fonte');
    expect(screen.getByRole('link', { name: 'm' })).toHaveAttribute('href', 'MAILTO:a@b.com');
    expect(screen.getByRole('link', { name: 'h' })).toHaveAttribute('href', 'HTTPS://hltv.org');
    expect(screen.getByRole('link', { name: 'www.hltv.org' })).toHaveAttribute('href', 'http://www.hltv.org');
    const note = screen.getByRole('link', { name: '1' });
    expect(note.getAttribute('href')).toMatch(/^#/);
    expect(note).not.toHaveAttribute('target');
    expect(note).not.toHaveAttribute('title');
  });
});
