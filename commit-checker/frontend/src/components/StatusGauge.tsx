import React from "react";

interface Props {
  score: number;
}

export const StatusGauge: React.FC<Props> = ({ score }) => {
  return (
    <div className="w-full bg-slate-800 p-4 rounded-xl border border-slate-700 shadow-md">
      <div className="flex justify-between items-center mb-2">
        <span className="text-xs font-bold text-emerald-400 tracking-wider uppercase">
          Affection Level
        </span>
        <span className="text-sm font-extrabold text-white">{score} / 100</span>
      </div>
      <div className="w-full bg-slate-900 rounded-full h-4 overflow-hidden border border-slate-700">
        <div
          className="bg-linear-to-r from-emerald-500 via-teal-400 to-pink-500 h-full transition-all duration-500 rounded-full"
          style={{ width: `${Math.min(100, Math.max(0, score))}%` }}
        />
      </div>
    </div>
  );
};
