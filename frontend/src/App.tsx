import { useEffect, useRef, useState } from 'react';
import { useGameData } from './hooks/useGameData';
import { AuthView } from './components/auth/AuthView';
import { CityView } from './components/city/CityView';
import { ClearCard } from './components/city/ClearCard';
import { GameOverCard } from './components/city/GameOverCard';
import { Banner } from './components/ui/Banner';
import { LoadingScreen } from './components/layout/LoadingScreen';
import { StarField } from './components/layout/StarField';
import { TopBar } from './components/layout/TopBar';
import { StockMarketPanel } from './components/market/StockMarketPanel';
import { BoardPanel } from './components/news/BoardPanel';
import { NewsPanel } from './components/news/NewsPanel';
import { PassbookPanel } from './components/passbook/PassbookPanel';

export function App() {
  const game = useGameData();
  const { player, bankStatus } = game;
  const [notice, setNotice] = useState<{ tone: 'success' | 'error'; text: string } | null>(null);
  const passbookRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!notice) return;
    const t = window.setTimeout(() => setNotice(null), 8000);
    return () => window.clearTimeout(t);
  }, [notice]);

  const startNext = async () => {
    const error = await game.replay();
    setNotice(error ? { tone: 'error', text: error } : { tone: 'success', text: '新しいぼうけんがはじまったよ！ 星の動きをよく見て、がんばろう。' });
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  let screen;
  if (game.initializing) {
    screen = <LoadingScreen />;
  } else if (!player) {
    screen = <AuthView onAuthenticated={game.signIn} />;
  } else {
    screen = (
      <div className="min-h-screen">
        <TopBar
          player={player}
          refreshing={game.refreshing}
          onRefresh={game.reload}
          onSignOut={game.signOut}
        />
        <main className="mx-auto grid max-w-[1280px] gap-7 px-4 pt-6 pb-16 sm:px-9">
          {notice && <Banner tone={notice.tone}>{notice.text}</Banner>}
          {bankStatus && !bankStatus.is_frozen && player.game_status === 'SETTLED' && (
            <ClearCard player={player} status={bankStatus} onNext={startNext} />
          )}
          {bankStatus?.is_frozen && (
            <GameOverCard
              player={player}
              status={bankStatus}
              transactions={game.transactions}
              onRestart={startNext}
              onReview={() => passbookRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })}
            />
          )}
          <CityView
            stocks={game.stocks}
            portfolio={game.portfolio}
            gameCycle={player.game_cycle}
            gameStatus={player.game_status}
          />
          <div className="grid items-start gap-6 lg:grid-cols-[minmax(320px,400px)_minmax(0,1fr)]">
            <div ref={passbookRef} className="scroll-mt-24 lg:sticky lg:top-24">
              <PassbookPanel
                subjectId={player.subject_id}
                status={bankStatus}
                transactions={game.transactions}
                stockValue={game.portfolio?.total_market_value ?? 0}
                onPrinted={game.reload}
              />
            </div>
            <div className="grid min-w-0 gap-6">
              <StockMarketPanel
                subjectId={player.subject_id}
                stocks={game.stocks}
                portfolio={game.portfolio}
                isFrozen={Boolean(bankStatus?.is_frozen)}
                onTraded={game.reload}
              />
              <NewsPanel news={game.news} onRefresh={game.reload} />
              <BoardPanel
                playerName={player.display_name}
                stocks={game.stocks}
                posts={game.posts}
                onPosted={game.reload}
              />
            </div>
          </div>
        </main>
      </div>
    );
  }

  return (
    <>
      <StarField />
      {screen}
    </>
  );
}

export default App;
