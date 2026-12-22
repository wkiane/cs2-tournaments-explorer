import type { ToolCall } from '../types/chat';

type ToolCallChipProps = { call: ToolCall };

const format = (v: unknown) => {
  if (typeof v !== 'object') return String(v);
  try {
    return JSON.stringify(v);
  } catch {
    return '…'; // aninhado fundo demais: estoura a pilha
  }
};

const summary = (input: ToolCall['input']) =>
  Object.entries(input).map(([k, v]) => `${k}: ${format(v)}`).join(', ');

export default function ToolCallChip({ call }: ToolCallChipProps) {
  const args = summary(call.input);
  return (
    <li className="max-w-full truncate border border-line bg-arena px-2 py-0.5 text-xs text-mist" title={args || undefined}>
      consultou{" "}<span className="font-semibold text-gold">{call.name}</span>
      {args && <span> · {args}</span>}
    </li>
  );
}
