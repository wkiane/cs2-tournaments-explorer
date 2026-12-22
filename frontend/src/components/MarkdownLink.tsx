import type { ComponentProps } from 'react';
import type { ExtraProps } from 'react-markdown';

type MarkdownLinkProps = ComponentProps<'a'> & ExtraProps;

export default function MarkdownLink({ href, children, id }: MarkdownLinkProps) {
  // Só destino absoluto ou âncora: relativo (`www.x`, `/matches`) abriria uma página do próprio app.
  const external = /^(https?:\/\/|mailto:)/i.test(href ?? '');
  if (!href || (!external && !href.startsWith('#'))) return <span>{children}</span>;
  return (
    <a
      id={id}
      href={href}
      title={external ? href : undefined}
      target={external ? '_blank' : undefined}
      rel={external ? 'noopener noreferrer' : undefined}
      className="text-gold underline underline-offset-2 hover:text-white focus-visible:outline-2 focus-visible:outline-gold"
    >
      {children}
    </a>
  );
}
