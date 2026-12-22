import type { ComponentProps } from 'react';
import type { ExtraProps } from 'react-markdown';

type MarkdownLinkProps = ComponentProps<'a'> & ExtraProps;

export default function MarkdownLink({ href, children, id }: MarkdownLinkProps) {
  // href vazio = URL barrada pelo filtro (javascript:, data:...): não vira link.
  if (!href) return <span>{children}</span>;
  const external = !href.startsWith('#');
  return (
    <a
      id={id}
      href={href}
      target={external ? '_blank' : undefined}
      rel={external ? 'noopener noreferrer' : undefined}
      className="text-gold underline underline-offset-2 hover:text-white focus-visible:outline-2 focus-visible:outline-gold"
    >
      {children}
    </a>
  );
}
