import type { ReactNode } from 'react';

interface Props {
  title: ReactNode;
  icon?: ReactNode;
  aside?: ReactNode;
  children: ReactNode;
  className?: string;
}

/** 半透明ガラスの見出し付きパネル */
export function Panel({ title, icon, aside, children, className = '' }: Props) {
  return (
    <section
      className={`rounded-[30px_18px_30px_18px] border border-glass-line bg-glass p-5 backdrop-blur-md sm:p-6 ${className}`}
    >
      <header className="mb-4 flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
        <h2 className="flex items-center gap-2.5 text-xl font-black tracking-wide [&>svg]:shrink-0 [&>svg]:text-star">
          {icon}
          {title}
        </h2>
        {aside}
      </header>
      {children}
    </section>
  );
}
