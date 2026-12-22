import type { ComponentProps } from 'react';
import type { ExtraProps } from 'react-markdown';

type MarkdownImageProps = ComponentProps<'img'> & ExtraProps;

// Nunca carrega a imagem: a URL poderia levar dados da conversa para fora.
export default function MarkdownImage({ alt }: MarkdownImageProps) {
  return <>{alt}</>;
}
