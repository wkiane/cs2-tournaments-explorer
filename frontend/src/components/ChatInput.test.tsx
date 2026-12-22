import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import ChatInput from './ChatInput';

function Controlled({ onSend }: { onSend: (text: string) => void }) {
  const [text, setText] = useState('');
  return <ChatInput text={text} onChange={setText} disabled={false} onSend={onSend} />;
}

describe('ChatInput', () => {
  it('Enter envia e limpa; contador atualiza', async () => {
    const onSend = vi.fn();
    render(<Controlled onSend={onSend} />);
    const box = screen.getByLabelText('Sua pergunta');
    await userEvent.type(box, 'oi');
    expect(screen.getByText(/^2\/2000/)).toBeInTheDocument();
    await userEvent.type(box, '{Enter}');
    expect(onSend).toHaveBeenCalledWith('oi');
    expect(box).toHaveValue('');
  });

  it('Shift+Enter quebra linha sem enviar', async () => {
    const onSend = vi.fn();
    render(<Controlled onSend={onSend} />);
    const box = screen.getByLabelText('Sua pergunta');
    await userEvent.type(box, 'a{Shift>}{Enter}{/Shift}b');
    expect(onSend).not.toHaveBeenCalled();
    expect(box).toHaveValue('a\nb');
  });

  it('desabilitado não envia', () => {
    render(<ChatInput text="oi" onChange={vi.fn()} disabled onSend={vi.fn()} />);
    expect(screen.getByLabelText('Sua pergunta')).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Enviar' })).toBeDisabled();
  });
});
