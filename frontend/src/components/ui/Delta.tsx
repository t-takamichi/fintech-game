import { ArrowDownRight, ArrowUpRight } from 'lucide-react';
import { signedYen } from '../../lib/format';

/** 上がった/下がったを矢印と色で示す（色だけに頼らない） */
export function Delta({ value }: { value: number }) {
  const up = value >= 0;
  return (
    <span className={`inline-flex items-center gap-0.5 text-sm font-bold ${up ? 'text-mint' : 'text-coral'}`}>
      {up ? <ArrowUpRight size={14} aria-hidden /> : <ArrowDownRight size={14} aria-hidden />}
      {signedYen(value)}
    </span>
  );
}
