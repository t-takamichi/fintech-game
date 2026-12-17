import type { ReactNode } from 'react';

const TONES = {
  error: 'border-coral bg-coral/15 text-[#ffc2d0]',
  success: 'border-mint bg-mint/15 text-[#c4fbe2]',
  warning: 'border-star bg-star/15 text-[#fff0b0]',
};

export function Banner({ tone, children }: { tone: keyof typeof TONES; children: ReactNode }) {
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      className={`mb-3 rounded-[10px] border px-3.5 py-2.5 text-sm font-bold ${TONES[tone]}`}
    >
      {children}
    </div>
  );
}
