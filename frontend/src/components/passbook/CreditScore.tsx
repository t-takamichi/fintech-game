import { ShieldCheck } from 'lucide-react';

export function CreditScore({ score }: { score: number }) {
  return (
    <div className="mt-4 rounded-xl bg-white/70 px-3.5 py-3">
      <div className="flex items-center justify-between text-sm font-bold text-paper-ink">
        <span className="inline-flex items-center gap-1.5">
          <ShieldCheck size={16} aria-hidden /> しんようスコア
        </span>
        <strong>{score} / 10</strong>
      </div>
      <div className="mt-2 flex gap-1" role="img" aria-label={`しんようスコア 10点中${score}点`}>
        {Array.from({ length: 10 }, (_, i) => i + 1).map((n) => (
          <div
            key={n}
            className={`h-2.5 flex-1 rounded-full ${
              n > score ? 'bg-paper-ink/12' : n <= 2 ? 'bg-coral' : 'bg-mint'
            }`}
          />
        ))}
      </div>
      <p className="mt-2 text-xs text-paper-dim">スコアが1になると、口座がとじられて取引できなくなるよ。</p>
    </div>
  );
}
