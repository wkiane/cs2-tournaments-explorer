type PaginationProps = {
  page: number;
  totalPages: number;
  perPage: number;
  onPage: (page: number) => void;
  onPerPage: (perPage: number) => void;
};

export const PER_PAGE_OPTIONS = [10, 20, 50];

const btn =
  'border border-line bg-panel px-3 py-1.5 hover:border-gold focus-visible:outline-2 focus-visible:outline-gold disabled:opacity-40 disabled:hover:border-line';

export default function Pagination({ page, totalPages, perPage, onPage, onPerPage }: PaginationProps) {
  return (
    <nav aria-label="Paginação" className="mt-4 flex flex-wrap items-center justify-between gap-3 text-sm">
      <div className="flex items-center gap-3">
        <button type="button" className={btn} disabled={page <= 1} onClick={() => onPage(page - 1)}>Anterior</button>
        <span aria-live="polite">página {page} de {totalPages}</span>
        <button type="button" className={btn} disabled={page >= totalPages} onClick={() => onPage(page + 1)}>Próxima</button>
      </div>
      <label className="flex items-center gap-2 text-mist">
        Por página
        <select
          value={perPage}
          onChange={(e) => onPerPage(Number(e.target.value))}
          className="border border-line bg-panel px-2 py-1.5 text-white focus-visible:outline-2 focus-visible:outline-gold"
        >
          {PER_PAGE_OPTIONS.map((n) => <option key={n} value={n}>{n}</option>)}
        </select>
      </label>
    </nav>
  );
}
