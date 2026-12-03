// ─── Shared main-agent chat store ─────────────────────────────────────────────
// Both FloatingMirror (mini-chat) and ChatPage (full chat) subscribe here so
// they always show the same conversation thread.

export interface SharedMsg {
  id: string;
  sender: "user" | "ai";
  text: string;
  timestamp: string;
  imageUrl?: string;
}

const INITIAL_MSGS: SharedMsg[] = [
  {
    id: "init-1",
    sender: "ai",
    text: "✨ 你好 Alisa！今日肤况检测完成，水分值 72%，T区出油偏高，建议今天重点补水保湿 💧",
    timestamp: "11:26",
  },
  {
    id: "init-2",
    sender: "user",
    text: "帮我分析一下昨晚新买的那款面霜，顺便看看T区毛孔的问题",
    timestamp: "11:27",
  },
  {
    id: "init-3",
    sender: "ai",
    text: "好的！我已经把成分分析任务交给了「成分分析师」，T区毛孔问题交给「肌肤侦探」处理～ 它们正在运行中，你可以在下方实时查看进度 👇",
    timestamp: "11:27",
  },
];

type Listener = () => void;

const _listeners = new Set<Listener>();
let _messages: SharedMsg[] = [...INITIAL_MSGS];

export const mainChatStore = {
  get: (): SharedMsg[] => _messages,

  add: (msg: SharedMsg): void => {
    _messages = [..._messages, msg];
    _listeners.forEach((fn) => fn());
  },

  subscribe: (fn: Listener): (() => void) => {
    _listeners.add(fn);
    return () => _listeners.delete(fn);
  },
};