"use client";

import { useEffect, useState, useCallback } from "react";
import { StatusResponse, Personality } from "@/types";
import { StatusGauge } from "@/components/StatusGauge";
import { CharacterView } from "@/components/CharacterView";
import {
  RefreshCw,
  Send,
  Terminal,
  ShieldAlert,
  Palette,
  Clock,
  UserCheck,
} from "lucide-react";

type Theme = "cyberpunk" | "terminal" | "retro" | "minimal";

export default function Home() {
  const [status, setStatus] = useState<StatusResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [testCommitMsg, setTestCommitMsg] = useState<string>(
    "feat: 10種類の性格とテーマ機能の実装",
  );
  const [personality, setPersonality] = useState<Personality>("tsundere");
  const [theme, setTheme] = useState<Theme>("cyberpunk");

  const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  const [repoName, setRepoName] = useState<string>("my-awesome-app");

  // ステータス取得（性格パラメータも付与）
  const fetchStatus = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetch(
        `${API_URL}/api/status?username=test-user&repo=${repoName}&personality=${personality}`,
      );
      if (res.ok) {
        const data = await res.json();
        setStatus(data);
        if (data.personality) {
          setPersonality(data.personality);
        }
      }
    } catch (err) {
      console.error("API Fetch Error:", err);
    } finally {
      setLoading(false);
    }
  }, [API_URL, repoName, personality]);

  // テスト用コミット送信（選択した personality を一緒に送る & レスポンスで画面即時更新）
  const handleSimulateCommit = async () => {
    if (!testCommitMsg.trim()) return;
    setLoading(true);
    try {
      const res = await fetch(`${API_URL}/api/webhook`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-GitHub-Event": "push",
          "X-Personality": personality, // 選択中の性格をヘッダーで送信
        },
        body: JSON.stringify({
          pusher: { name: "test-user" },
          repository: { name: repoName },
          commits: [{ id: String(Date.now()), message: testCommitMsg }],
        }),
      });

      if (res.ok) {
        const data = await res.json();
        // 🎯 prev に型 (StatusResponse | null) を指定して any エラーを回避！
        if (data.ai_message) {
          setStatus((prev: StatusResponse | null) =>
            prev
              ? {
                  ...prev,
                  latest_message: data.ai_message,
                  time_formatted: "たった今",
                }
              : null,
          );
        }
      }
    } catch (err) {
      console.error("Webhook Simulation Error:", err);
    } finally {
      setLoading(false);
    }
  };

  // 🎯 性格選択が変更された時にバックエンドへ即時保存
  const handlePersonalityChange = async (newPersonality: Personality) => {
    setPersonality(newPersonality);
    try {
      await fetch(`${API_URL}/api/personality`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ personality: newPersonality }),
      });
    } catch (err) {
      console.error("Personality Update Error:", err);
    }
  };

  const handleResetAffectionScore = async () => {
    setLoading(true);
    try {
      const res = await fetch(`${API_URL}/api/affection/reset`, {
        method: "POST",
      });

      if (res.ok) {
        setStatus((prev) => (prev ? { ...prev, affection_score: 0 } : prev));
      }
    } catch (err) {
      console.error("Affection Reset Error:", err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    let ignore = false;
    const init = async () => {
      try {
        const res = await fetch(`${API_URL}/api/status?username=test-user`);
        if (res.ok && !ignore) {
          const data = await res.json();
          setStatus(data);
          if (data.personality) {
            setPersonality(data.personality);
          }
        }
      } catch (err) {
        console.error("API Fetch Error:", err);
      }
    };
    init();
    return () => {
      ignore = true;
    };
  }, [API_URL]);

  // テーマごとの背景・アクセントスタイルの定義
  const themeStyles = {
    cyberpunk: {
      bg: "bg-slate-950 text-slate-100",
      card: "bg-slate-900/90 border-slate-800 shadow-emerald-950/20",
      accent: "from-emerald-400 to-teal-200",
      button: "bg-emerald-600 hover:bg-emerald-500 text-white",
      badge: "bg-emerald-950/80 border-emerald-800/60 text-emerald-400",
    },
    terminal: {
      bg: "bg-black text-green-400 font-mono",
      card: "bg-zinc-950 border-green-800/60 shadow-green-950/40",
      accent: "from-green-400 to-emerald-500",
      button: "bg-green-700 hover:bg-green-600 text-black font-bold",
      badge: "bg-green-950 border-green-800 text-green-400",
    },
    retro: {
      bg: "bg-indigo-950 text-amber-200",
      card: "bg-indigo-900/80 border-purple-700 shadow-purple-950/50",
      accent: "from-pink-400 to-amber-300",
      button: "bg-pink-600 hover:bg-pink-500 text-white",
      badge: "bg-purple-950 border-purple-800 text-pink-300",
    },
    minimal: {
      bg: "bg-neutral-900 text-neutral-200",
      card: "bg-neutral-800/70 border-neutral-700 shadow-none",
      accent: "from-neutral-200 to-neutral-400",
      button: "bg-neutral-700 hover:bg-neutral-600 text-white",
      badge: "bg-neutral-900 border-neutral-700 text-neutral-300",
    },
  }[theme];

  return (
    <main
      className={`min-h-screen ${themeStyles.bg} transition-colors duration-300 flex flex-col items-center p-4 md:p-8`}
    >
      <div className="w-full max-w-5xl flex flex-col gap-6">
        {/* PC向けワイドヘッダー */}
        <header
          className={`flex flex-col sm:flex-row justify-between items-center border-b border-slate-800/80 pb-4 gap-4`}
        >
          <div className="flex items-center gap-3">
            <Terminal className="text-emerald-400 w-7 h-7" />
            <div>
              <h1
                className={`text-xl font-black tracking-wider bg-linear-to-r ${themeStyles.accent} bg-clip-text text-transparent`}
              >
                COMMIT MONITER
              </h1>
              <p className="text-xs text-slate-500 font-mono">
                Dev-Motivation Buddy Engine
              </p>
            </div>
          </div>

          <div className="flex items-center gap-3">
            {/* テーマ切替 */}
            <div className="flex items-center gap-2 bg-slate-900 border border-slate-800 rounded-lg px-3 py-1.5 text-xs">
              <Palette className="w-3.5 h-3.5 text-slate-400" />
              <select
                value={theme}
                onChange={(e) => setTheme(e.target.value as Theme)}
                className="bg-transparent text-slate-300 focus:outline-none font-medium cursor-pointer"
              >
                <option
                  value="cyberpunk"
                  className="bg-slate-900 text-slate-100"
                >
                  Cyberpunk
                </option>
                <option
                  value="terminal"
                  className="bg-slate-900 text-slate-100"
                >
                  Terminal
                </option>
                <option value="retro" className="bg-slate-900 text-slate-100">
                  Retro Game
                </option>
                <option value="minimal" className="bg-slate-900 text-slate-100">
                  Minimal
                </option>
              </select>
            </div>

            {/* リフレッシュボタン */}
            <button
              onClick={fetchStatus}
              disabled={loading}
              className="p-2 bg-slate-900 border border-slate-800 rounded-lg text-slate-400 hover:text-emerald-400 transition"
              title="ステータス更新"
            >
              <RefreshCw
                className={`w-4 h-4 ${loading ? "animate-spin" : ""}`}
              />
            </button>
          </div>
        </header>

        {/* 2カラムレイアウト（PC時） */}
        {status ? (
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            {/* 左カラム (lg: 7列) : キャラクター & メッセージ */}
            <section
              className={`lg:col-span-7 border ${themeStyles.card} rounded-2xl p-6 flex flex-col items-center justify-center shadow-2xl`}
            >
              <div className="flex justify-between items-center w-full mb-2">
                <span className="text-xs font-mono uppercase tracking-widest text-slate-400 flex items-center gap-1.5">
                  <UserCheck className="w-3.5 h-3.5 text-emerald-400" />
                  Buddy Status
                </span>
                <span
                  className={`text-xs px-2.5 py-0.5 rounded-full border font-mono ${themeStyles.badge}`}
                >
                  {status.time_formatted
                    ? `${status.time_formatted}にコミット`
                    : "たった今"}
                </span>
              </div>

              <CharacterView
                status={status.emotional_status}
                message={status.latest_message}
              />
            </section>

            {/* 右カラム (lg: 5列) : 好感度ゲージ & 操作コンソール */}
            <section className="lg:col-span-5 flex flex-col gap-6">
              {/* 好感度ゲージ */}
              <div
                className={`border ${themeStyles.card} rounded-2xl p-5 shadow-xl`}
              >
                <StatusGauge score={status.affection_score} />
                <button
                  onClick={handleResetAffectionScore}
                  disabled={loading}
                  className="mt-4 w-full bg-rose-600 hover:bg-rose-500 disabled:opacity-50 text-white font-bold px-4 py-2 rounded-lg text-sm transition"
                >
                  affection_score を 0 にリセット
                </button>
              </div>

              {/* コンソールエリア */}
              <div
                className={`border ${themeStyles.card} rounded-2xl p-5 shadow-xl flex flex-col gap-4`}
              >
                <h2 className="text-xs font-bold uppercase tracking-wider text-slate-400 flex items-center gap-1.5">
                  <Clock className="w-3.5 h-3.5 text-emerald-400" />
                  Developer Console
                </h2>

                {/* リポジトリ選択フォーム */}
                <div className="flex flex-col gap-1.5">
                  <label className="text-xs text-slate-400">
                    Target Repository:
                  </label>
                  <input
                    type="text"
                    value={repoName}
                    onChange={(e) => setRepoName(e.target.value)}
                    placeholder="リポジトリ名を入力 (例: my-awesome-app)"
                    className="bg-slate-950 border border-slate-800 text-slate-200 font-mono rounded-lg p-2 text-xs focus:outline-none focus:border-emerald-500"
                  />
                </div>

                {/* 10種類の性格切替 */}
                <div className="flex flex-col gap-1.5">
                  <label className="text-xs text-slate-400">
                    AI Personality Mode:
                  </label>
                  <select
                    value={personality}
                    onChange={(e) =>
                      handlePersonalityChange(e.target.value as Personality)
                    }
                    className="bg-slate-950 border border-slate-800 text-emerald-400 font-bold rounded-lg p-2.5 text-sm focus:outline-none cursor-pointer"
                  >
                    <option value="tsundere">ツンデレ (Tsundere)</option>
                    <option value="strict">厳しい / 鬼上司 (Strict)</option>
                    <option value="standard">標準 / 友達 (Standard)</option>
                    <option value="gentle">優しい / 先輩 (Gentle)</option>
                    <option value="passionate">
                      熱血 / コーチ (Passionate)
                    </option>
                    <option value="cool">クール / 天才 (Cool)</option>
                    <option value="relaxed">のんびり / 脱力 (Relaxed)</option>
                    <option value="innocent">無邪気 / 天然 (Innocent)</option>
                    <option value="timid">臆病 / 気弱 (Timid)</option>
                    <option value="british">英国風 / 皮肉屋 (British)</option>
                  </select>
                </div>

                {/* 疑似コミット送信フォーム */}
                <div className="flex flex-col gap-2 mt-2 pt-4 border-t border-slate-800">
                  <label className="text-xs text-slate-400">
                    Simulate Push (Demo):
                  </label>
                  <div className="flex gap-2">
                    <input
                      type="text"
                      value={testCommitMsg}
                      onChange={(e) => setTestCommitMsg(e.target.value)}
                      placeholder="コミットメッセージを入力"
                      className="flex-1 bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-sm text-slate-200 focus:outline-none focus:border-emerald-500"
                    />
                    <button
                      onClick={handleSimulateCommit}
                      disabled={loading}
                      className={`${themeStyles.button} font-bold px-4 py-2 rounded-lg text-sm flex items-center gap-1.5 transition disabled:opacity-50`}
                    >
                      <Send className="w-3.5 h-3.5" />
                      Push
                    </button>
                  </div>
                </div>
              </div>
            </section>
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center p-12 bg-slate-900/50 rounded-2xl border border-slate-800 text-slate-500 gap-3">
            <ShieldAlert className="w-10 h-10 text-amber-500" />
            <p className="text-sm font-medium">
              バックエンドサーバーに接続できません
            </p>
          </div>
        )}
      </div>
    </main>
  );
}
