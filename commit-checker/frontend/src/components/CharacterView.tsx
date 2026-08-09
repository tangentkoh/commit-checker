import React from "react";

interface CharacterViewProps {
  status: string;
  message: string;
}

export const CharacterView: React.FC<CharacterViewProps> = ({
  status,
  message,
}) => {
  // 感情ステータスごとの顔文字定義
  const getKaomoji = (st: string) => {
    switch (st) {
      case "dere":
        return "(  *´-`*  )";
      case "tsun":
        return "(  ಠ_ಠ  )";
      case "akire":
        return "(  ; -_-  )";
      case "anshun":
        return "(  u_u  )";
      default:
        return "(  ಠ_ಠ  )";
    }
  };

  return (
    <div className="flex flex-col items-center justify-center w-full my-4 gap-6">
      {/* 🎯 顔文字表示エリア（改行防止 & 固定サイズ化） */}
      <div className="w-48 h-48 sm:w-56 sm:h-56 rounded-3xl bg-slate-950/80 border-2 border-emerald-500/30 flex items-center justify-center shadow-inner p-4">
        <span className="text-2xl sm:text-3xl font-mono font-bold text-emerald-400 whitespace-nowrap select-none tracking-widest">
          {getKaomoji(status)}
        </span>
      </div>

      {/* フキダシ・AIメッセージ */}
      <div className="relative w-full max-w-xl bg-slate-900 border border-slate-800 rounded-2xl p-5 text-center shadow-lg">
        {/* フキダシの三角形 */}
        <div className="absolute -top-3 left-1/2 -translate-x-1/2 w-0 h-0 border-l-8 border-l-transparent border-r-8 border-r-transparent border-b-8 border-b-slate-900" />

        <p className="text-sm sm:text-base text-slate-100 font-medium leading-relaxed tracking-wide">
          「{message}」
        </p>
      </div>
    </div>
  );
};
