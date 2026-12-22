import type { ComponentProps } from 'react';
import type { ExtraProps } from 'react-markdown';

type MarkdownTableProps = ComponentProps<'table'> & ExtraProps;

export default function MarkdownTable({ children }: MarkdownTableProps) {
  return (
    // tabIndex: quem usa teclado precisa focar a região para rolar.
    <div role="region" aria-label="Tabela" tabIndex={0} className="overflow-x-auto focus-visible:outline-2 focus-visible:outline-gold">
      <table className="w-full border-collapse text-sm tabular-nums [&_td]:border-b [&_td]:border-line [&_td]:px-3 [&_td]:py-1.5 [&_th]:border-b-2 [&_th]:border-gold [&_th]:px-3 [&_th]:py-1.5 [&_th]:text-left [&_th]:text-mist">
        {children}
      </table>
    </div>
  );
}
