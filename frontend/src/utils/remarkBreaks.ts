type Node = { type: string; value?: string; children?: Node[] };

// Plugin remark: cada quebra de linha simples vira <br>, como o texto puro fazia.
// Só mexe em nós de texto; blocos de código e código em linha ficam como estão.
export default function remarkBreaks() {
  const walk = (node: Node) => {
    node.children = node.children?.flatMap((child) => {
      if (child.type !== 'text') {
        walk(child);
        return [child];
      }
      return (child.value ?? '')
        .split(/\r?\n/)
        .flatMap((value, i) => [...(i ? [{ type: 'break' }] : []), { type: 'text', value }]);
    });
  };
  return walk;
}
