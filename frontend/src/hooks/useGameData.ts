import { useCallback, useEffect, useState } from 'react';
import { api } from '../api';
import { errorMessage } from '../lib/format';
import type {
  BankAccountStatus,
  BankTransaction,
  BatchExecutionResult,
  BoardPostView,
  PlayerProfile,
  Portfolio,
  StockView,
} from '../types';

const STORAGE_KEY = 'fintech_game_subject_id';

/** ログイン中プレイヤーと、画面に必要なすべてのゲームデータを管理する */
export function useGameData() {
  const [player, setPlayer] = useState<PlayerProfile | null>(null);
  const [bankStatus, setBankStatus] = useState<BankAccountStatus | null>(null);
  const [transactions, setTransactions] = useState<BankTransaction[]>([]);
  const [stocks, setStocks] = useState<StockView[]>([]);
  const [portfolio, setPortfolio] = useState<Portfolio | null>(null);
  const [news, setNews] = useState<BatchExecutionResult[]>([]);
  const [posts, setPosts] = useState<BoardPostView[]>([]);
  const [initializing, setInitializing] = useState(true);
  const [refreshing, setRefreshing] = useState(false);

  const load = useCallback(async (subjectId: string) => {
    setRefreshing(true);
    try {
      const [prof, status, history, stockList, pf, newsList, postList] = await Promise.all([
        api.getProfile(subjectId),
        api.getBankStatus(subjectId),
        api.getBankHistory(subjectId),
        api.listStocks(),
        api.getPortfolio(subjectId),
        api.listNews(10),
        api.listBoardPosts(30),
      ]);
      setPlayer(prof);
      setBankStatus(status);
      setTransactions(history);
      setStocks(stockList);
      setPortfolio(pf);
      setNews(newsList);
      setPosts(postList);
    } catch {
      localStorage.removeItem(STORAGE_KEY);
      setPlayer(null);
    } finally {
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    const savedId = localStorage.getItem(STORAGE_KEY);
    if (!savedId) {
      setInitializing(false);
      return;
    }
    void load(savedId).finally(() => setInitializing(false));
  }, [load]);

  const reload = useCallback(() => {
    if (player) void load(player.subject_id);
  }, [player, load]);

  const signIn = useCallback(
    (p: PlayerProfile) => {
      localStorage.setItem(STORAGE_KEY, p.subject_id);
      setPlayer(p);
      void load(p.subject_id);
    },
    [load],
  );

  const signOut = useCallback(() => {
    localStorage.removeItem(STORAGE_KEY);
    setPlayer(null);
    setBankStatus(null);
    setTransactions([]);
    setPortfolio(null);
  }, []);

  /** 次の冒険（またはゲームオーバーからの再挑戦）を始める。失敗したらエラーメッセージを返す */
  const replay = useCallback(async (): Promise<string | null> => {
    if (!player) return null;
    try {
      await api.replay(player.subject_id);
      await load(player.subject_id);
      return null;
    } catch (err) {
      return errorMessage(err, 'はじめられませんでした。もう一度ためしてください');
    }
  }, [player, load]);

  return {
    player,
    bankStatus,
    transactions,
    stocks,
    portfolio,
    news,
    posts,
    initializing,
    refreshing,
    reload,
    signIn,
    signOut,
    replay,
  };
}
