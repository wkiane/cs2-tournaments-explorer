import type { ComponentProps } from 'react';
import type { ExtraProps } from 'react-markdown';

type MarkdownCodeBlockProps = ComponentProps<'pre'> & ExtraProps;

export default function MarkdownCodeBlock({ children }: MarkdownCodeBlockProps) {
  return (
    <pre
      role="region"
      aria-label="Código"
      tabIndex={0}
      className="overflow-x-auto border border-line bg-arena p-3 focus-visible:outline-2 focus-visible:outline-gold"
    >
      {children}
    </pre>
  );
}
