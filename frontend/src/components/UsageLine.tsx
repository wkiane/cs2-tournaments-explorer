import type { TokenUsage } from '../types/chat';
import { formatTokens } from '../utils/format';

type UsageLineProps = { usage: TokenUsage };

export default function UsageLine({ usage }: UsageLineProps) {
  const total = usage.inputTokens + usage.outputTokens;
  if (total === 0) return null;
  return (
    <p className="text-xs text-mist">
      {formatTokens(total)} · {usage.inputTokens.toLocaleString('pt-BR')} de entrada · {usage.outputTokens.toLocaleString('pt-BR')} de saída
    </p>
  );
}
