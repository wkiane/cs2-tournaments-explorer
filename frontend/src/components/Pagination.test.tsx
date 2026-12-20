import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import Pagination from './Pagination';

describe('Pagination', () => {
  it('desabilita anterior na primeira página e navega para a próxima', async () => {
    const onPage = vi.fn();
    render(<Pagination page={1} totalPages={3} perPage={20} onPage={onPage} onPerPage={vi.fn()} />);
    expect(screen.getByText('página 1 de 3')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Anterior' })).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: 'Próxima' }));
    expect(onPage).toHaveBeenCalledWith(2);
  });

  it('troca o por página', async () => {
    const onPerPage = vi.fn();
    render(<Pagination page={1} totalPages={1} perPage={20} onPage={vi.fn()} onPerPage={onPerPage} />);
    await userEvent.selectOptions(screen.getByLabelText('Por página'), '50');
    expect(onPerPage).toHaveBeenCalledWith(50);
  });
});
