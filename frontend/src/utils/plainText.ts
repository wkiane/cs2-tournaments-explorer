/** Markdown sem as marcas mais comuns, para o leitor de tela. Não é um parser. */
export function plainText(md: string): string {
  return md
    .replace(/^\s*\|?[\s:|-]*-{3}[\s:|-]*$/gm, '') // separador de tabela e linha horizontal
    .replace(/^\s*(#{1,6}|>)\s+/gm, '')
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\*\*|__|~~|`/g, '')
    .replace(/(^|\s)\*(\S[^*\n]*?)\*/g, '$1$2')
    .replace(/^[ \t]*\|(.*)\|[ \t]*$/gm, (_, row: string) => row.split('|').map((c) => c.trim()).join(', '))
    .replace(/\n{2,}/g, '\n')
    .trim();
}
