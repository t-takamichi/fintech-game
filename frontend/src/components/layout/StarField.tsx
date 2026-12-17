/** 画面全体の背景。星空と星雲。操作の邪魔をしないよう固定表示 */
export function StarField() {
  return (
    <div aria-hidden className="fixed inset-0 -z-10 overflow-hidden bg-linear-to-b from-space-0 via-space-1 to-[#1d1160]">
      <div className="nebula absolute -inset-[10%]" />
      <div className="stars-far absolute inset-0 opacity-80" />
      <div className="stars-near absolute inset-0 animate-twinkle" />
    </div>
  );
}
