import { useState, useRef, useEffect } from "react";
import { motion, AnimatePresence } from "motion/react";
import {
  ArrowLeft,
  MoreVertical,
  Share2,
  FileText,
  ArrowUp,
  Plus,
  Mic,
  Volume2,
  ChevronDown,
  X,
  Calendar,
  Search,
  ChevronRight,
  Sparkles,
} from "lucide-react";
import fairyImg from "figma:asset/5d4fddad93d27d320f58453e2e5ce1f7850d2aa7.png";

interface Message {
  id: string;
  sender: "user" | "ai";
  content: string | React.ReactNode;
  timestamp: string;
}

interface DeepReportPageProps {
  onBack: () => void;
}

const INITIAL_MESSAGES: Message[] = [
  {
    id: "1",
    sender: "ai",
    content: "你好！我是深度报告助手，可以为你提供详细的皮肤分析报告。有什么想了解的吗？",
    timestamp: "14:20",
  },
];

const MOCK_HISTORY = [
  {
    id: "report-1",
    title: "3月深度肌肤分析报告",
    date: "2026-03-15",
    summary: "T区油脂分泌偏旺，脸颊轻微干燥缺水，建议增加补水频次",
    highlight: "毛孔较上次改善明显，收缩效果显著",
    tags: ["水油失衡", "换季敏感"],
    aiAdvice: "建议使用含神经酰胺的面霜加强屏障修复",
    month: "2026-03",
  },
  {
    id: "report-2",
    title: "2月深度肌肤分析报告",
    date: "2026-02-15",
    summary: "整体肤色较均匀，眼周细纹有加深趋势，需注意眼部护理",
    highlight: "黑眼圈较上月减轻，肤色提亮可见",
    tags: ["眼周细纹", "肤色均匀"],
    aiAdvice: "每晚使用含维A醇眼霜，配合穴位按摩",
    month: "2026-02",
  },
  {
    id: "report-3",
    title: "1月深度肌肤分析报告",
    date: "2026-01-15",
    summary: "皮肤屏障功能良好，角质层含水量达标，光泽度持续提升",
    highlight: "连续护肤28天达成，屏障修复完成",
    tags: ["屏障健康", "光泽提升"],
    aiAdvice: "当前方案效果显著，可加入抗氧化精华",
    month: "2026-01",
  },
  {
    id: "report-4",
    title: "12月深度肌肤分析报告",
    date: "2025-12-15",
    summary: "冬季干燥导致法令纹区域需关注，补水方案见效明显",
    highlight: "补水方案见效，干燥情况好转",
    tags: ["干燥好转", "法令纹"],
    aiAdvice: "可适当减少厚重面霜，过渡到轻薄质地产品",
    month: "2025-12",
  },
];

const AVAILABLE_MONTHS = ["2026年3月", "2026年2月", "2026年1月", "2025年12月"];
const MONTH_MAP: Record<string, string> = {
  "2026年3月": "2026-03",
  "2026年2月": "2026-02",
  "2026年1月": "2026-01",
  "2025年12月": "2025-12",
};

export function DeepReportPage({ onBack }: DeepReportPageProps) {
  const [messages, setMessages] = useState<Message[]>(INITIAL_MESSAGES);
  const [inputText, setInputText] = useState("");
  const [showMenu, setShowMenu] = useState(false);
  const [showHistory, setShowHistory] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  useEffect(() => { scrollToBottom(); }, [messages]);

  const handleSend = () => {
    if (!inputText.trim()) return;
    const now = new Date().toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" });
    const newMessage: Message = { id: Date.now().toString(), sender: "user", content: inputText, timestamp: now };
    setMessages([...messages, newMessage]);
    setInputText("");
    setTimeout(() => {
      setMessages((prev) => [...prev, {
        id: (Date.now() + 1).toString(),
        sender: "ai",
        content: "收到！我正在为你分析最新的皮肤数据，请稍等片刻...",
        timestamp: new Date().toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" }),
      }]);
    }, 600);
  };

  const filteredHistory = searchQuery.trim()
    ? MOCK_HISTORY.filter((r) => r.title.includes(searchQuery) || r.date.includes(searchQuery) || r.summary.includes(searchQuery))
    : MOCK_HISTORY;

  if (showHistory) {
    return <HistoryView onBack={() => setShowHistory(false)} reports={filteredHistory} searchQuery={searchQuery} onSearchChange={setSearchQuery} />;
  }

  const hasInput = inputText.trim().length > 0;

  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#FFFFFF", color: "#333333" }}>
      {/* ── Status Bar ── */}
      <div className="px-6 pt-3 pb-1 flex justify-between items-center z-20" style={{ backgroundColor: "#FDF0EB", fontSize: "12px", color: "#C4917E" }}>
        <span>14:20</span>
        <span>79%</span>
      </div>

      {/* ── Header (same as ChatPage) ── */}
      <header className="flex items-center px-4 sticky top-0 z-10" style={{ height: "60px", backgroundColor: "#FDF0EB", borderBottom: "none" }}>
        <button onClick={onBack} className="p-2 -ml-2 rounded-full transition-colors active:scale-95" style={{ color: "#C4917E" }}>
          <ArrowLeft size={24} strokeWidth={2} />
        </button>
        <div
          className="w-8 h-8 rounded-full flex items-center justify-center mx-2 flex-shrink-0"
          style={{
            backgroundColor: "#FFFFFF",
            border: "2px solid rgba(212,176,106,0.6)",
            boxShadow: "0 0 0 3px rgba(212,176,106,0.15)",
            overflow: "hidden",
          }}
        >
          <FileText size={16} strokeWidth={1.8} style={{ color: "#D4B06A" }} />
        </div>

        <div className="flex-1 min-w-0 flex flex-col justify-center" style={{ gap: "1px" }}>
          <span style={{ fontSize: "17px", fontWeight: 400, color: "#333333" }}>深度报告</span>
          <span style={{ fontSize: "11px", color: "rgba(196,145,126,0.7)", lineHeight: 1, letterSpacing: "0.01em" }}>
            内容由AI生成
          </span>
        </div>

        <div className="flex items-center gap-0.5">
          <button className="p-2 rounded-full transition-colors active:scale-95" style={{ color: "#C4917E" }}>
            <Share2 size={20} strokeWidth={2} />
          </button>
          <div style={{ position: "relative" }}>
            <button
              onClick={() => setShowMenu(!showMenu)}
              className="p-2 rounded-full transition-colors active:scale-95"
              style={{ color: "#C4917E" }}
            >
              <MoreVertical size={20} strokeWidth={2} />
            </button>
          </div>
        </div>
      </header>

      {/* Menu Dropdown */}
      <AnimatePresence>
        {showMenu && (
          <>
            <motion.div
              initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
              onClick={() => setShowMenu(false)}
              style={{ position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.2)", zIndex: 100 }}
            />
            <motion.div
              initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -10 }}
              style={{
                position: "absolute", top: "100px", right: "16px",
                backgroundColor: "#FFFFFF", borderRadius: "12px",
                boxShadow: "0 4px 20px rgba(0,0,0,0.15)", zIndex: 101,
                overflow: "hidden", minWidth: "160px",
              }}
            >
              <button
                onClick={() => { setShowMenu(false); setShowHistory(true); }}
                style={{
                  width: "100%", padding: "14px 16px", background: "none",
                  border: "none", cursor: "pointer", display: "flex",
                  alignItems: "center", gap: "10px", textAlign: "left",
                }}
                onMouseEnter={(e) => (e.currentTarget.style.backgroundColor = "#F9F9F9")}
                onMouseLeave={(e) => (e.currentTarget.style.backgroundColor = "transparent")}
              >
                <FileText size={16} style={{ color: "#D4B06A" }} strokeWidth={2} />
                <span style={{ fontSize: "14px", color: "#2B2B2B" }}>查看历史报告</span>
              </button>
            </motion.div>
          </>
        )}
      </AnimatePresence>

      {/* ── Chat Area (same as ChatPage) ── */}
      <div className="flex-1 overflow-y-auto no-scrollbar px-5 py-5 space-y-8 pb-6" style={{ backgroundColor: "#FFFFFF" }}>
        {messages.map((msg) => (
          <motion.div
            key={msg.id}
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.2 }}
            className={`flex w-full ${msg.sender === "user" ? "justify-end" : "justify-start"}`}
          >
            <div className={`${msg.sender === "user" ? "max-w-[82%]" : "w-full"}`}>
              {msg.sender === "user" ? (
                <div
                  className="px-5 py-3.5 rounded-[20px] rounded-tr-[6px]"
                  style={{ backgroundColor: "#FAE8DF", color: "#7A4030", fontSize: "16px", lineHeight: "1.75", wordBreak: "break-word" }}
                >
                  {msg.content}
                </div>
              ) : (
                <div className="space-y-3">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-1.5">
                      <FileText size={15} strokeWidth={2} style={{ color: "#D4B06A" }} />
                      <span style={{ fontSize: "14px", color: "#666666", fontWeight: 400 }}>显示思考过程</span>
                      <ChevronDown size={14} style={{ color: "#999999" }} />
                    </div>
                    <button className="p-1.5 rounded-full transition-colors hover:bg-[#EEEEEE]" style={{ color: "#999999" }}>
                      <Volume2 size={17} strokeWidth={2} />
                    </button>
                  </div>
                  <div style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                    {msg.content}
                  </div>
                </div>
              )}
            </div>
          </motion.div>
        ))}
        <div ref={messagesEndRef} />
      </div>

      {/* ── Input Area (same as ChatPage) ── */}
      <div className="sticky bottom-0 px-4 pb-8 pt-3" style={{ backgroundColor: "#FFFFFF" }}>
        <div
          className="flex flex-col gap-0"
          style={{ backgroundColor: "#FFFFFF", borderRadius: "24px", border: "1px solid #EEEEEE", boxShadow: "0 4px 24px 0 rgba(0,0,0,0.10), 0 1.5px 6px 0 rgba(0,0,0,0.06)", overflow: "hidden" }}
        >
          <div className="px-5 pt-4 pb-2">
            <input
              type="text"
              value={inputText}
              onChange={(e) => setInputText(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && handleSend()}
              placeholder="问问深度报告"
              className="w-full bg-transparent focus:outline-none"
              style={{ fontSize: "16px", color: "#333333", caretColor: "#D4B06A" }}
            />
          </div>
          <div className="flex items-center px-3 pb-3 pt-1">
            <button className="p-2 rounded-full transition-colors hover:bg-[#EEEEEE]" style={{ color: "#666666" }}>
              <Plus size={22} strokeWidth={2} />
            </button>
            <div className="flex-1" />
            <motion.button
              key={hasInput ? "send" : "mic"}
              initial={{ scale: 0.8, opacity: 0 }}
              animate={{ scale: 1, opacity: 1 }}
              transition={{ duration: 0.15 }}
              onClick={hasInput ? handleSend : undefined}
              className="p-2 rounded-full transition-all active:scale-95"
              style={{ backgroundColor: hasInput ? "#D4B06A" : "transparent", color: hasInput ? "#FFFFFF" : "#666666" }}
            >
              {hasInput ? <ArrowUp size={22} strokeWidth={2.5} /> : <Mic size={22} strokeWidth={2} />}
            </motion.button>
          </div>
        </div>
      </div>
    </div>
  );
}

// ── Sparkle star for history cards ──
function SparkStar({ left, top, size, delay }: { left: string; top: string; size: number; delay: number }) {
  return (
    <motion.div
      style={{ position: "absolute", left, top, width: size, height: size, pointerEvents: "none" }}
      animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.8, 1.2, 0.8] }}
      transition={{ duration: 3, delay, repeat: Infinity, ease: "easeInOut" }}
    >
      <svg viewBox="0 0 24 24" width={size} height={size}>
        <path d="M12 2L13.5 9.5L20 12L13.5 14.5L12 22L10.5 14.5L4 12L10.5 9.5Z" fill="none" stroke="#D4B06A" strokeWidth="1.5" opacity="0.6" />
      </svg>
    </motion.div>
  );
}

// History View Component
function HistoryView({
  onBack, reports, searchQuery, onSearchChange,
}: {
  onBack: () => void;
  reports: typeof MOCK_HISTORY;
  searchQuery: string;
  onSearchChange: (q: string) => void;
}) {
  const [selectedMonth, setSelectedMonth] = useState("全部");
  const [showMonthPicker, setShowMonthPicker] = useState(false);

  const filtered = selectedMonth === "全部"
    ? reports
    : reports.filter((r) => r.month === MONTH_MAP[selectedMonth]);

  return (
    <div className="flex flex-col h-screen font-sans" style={{ background: "linear-gradient(180deg, #FFF0ED 0%, #FFF7F5 20%, #FFF6F4 100%)", position: "relative" }}>
      {/* ── Page Corner Line Decorations ── */}
      <div style={{ position: "absolute", top: 8, left: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 8, right: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, left: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, right: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />

      {/* Background sparkles */}
      <SparkStar left="8%" top="15%" size={12} delay={0} />
      <SparkStar left="88%" top="10%" size={10} delay={1} />
      <SparkStar left="75%" top="35%" size={11} delay={1.8} />
      <SparkStar left="12%" top="60%" size={9} delay={2.5} />
      {/* Decorative top line */}
      <div style={{ position: "absolute", top: 0, left: "8%", right: "8%", height: "1px", background: "linear-gradient(90deg, transparent, rgba(212,176,106,0.4), transparent)", zIndex: 10 }} />

      {/* Header */}
      <div className="flex items-center justify-between px-4 pt-12 pb-3 relative z-10">
        <button onClick={onBack} className="w-10 h-10 rounded-full flex items-center justify-center" style={{ background: "rgba(255,255,255,0.7)", border: "1px solid #F1E6E4", cursor: "pointer" }}>
          <ArrowLeft size={20} style={{ color: "#6B4F3F" }} strokeWidth={2} />
        </button>
        <h1 style={{ fontSize: "18px", fontWeight: 600, color: "#6B4F3F" }}>历史报告</h1>
        <div style={{ width: 40 }} />
      </div>

      {/* Search + Month picker */}
      <div className="px-4 pb-3 space-y-3 relative z-10">
        <div style={{ display: "flex", alignItems: "center", gap: "8px", backgroundColor: "rgba(255,255,255,0.85)", borderRadius: "12px", padding: "10px 14px", border: "1px solid #F1E6E4" }}>
          <Search size={16} style={{ color: "#8A8A8A", flexShrink: 0 }} />
          <input
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="搜索报告关键词..."
            style={{ flex: 1, background: "none", border: "none", outline: "none", fontSize: "14px", color: "#2B2B2B", caretColor: "#D4B06A" }}
          />
          {searchQuery && (
            <button onClick={() => onSearchChange("")} style={{ background: "none", border: "none", cursor: "pointer", padding: 0 }}>
              <X size={14} style={{ color: "#8A8A8A" }} />
            </button>
          )}
        </div>

        <div className="relative">
          <button
            onClick={() => setShowMonthPicker(!showMonthPicker)}
            className="flex items-center gap-2"
            style={{ background: "rgba(255,255,255,0.8)", border: "1px solid rgba(212,176,106,0.3)", borderRadius: "20px", padding: "6px 14px", cursor: "pointer", fontSize: "13px", color: "#6B4F3F", fontWeight: 500 }}
          >
            <Calendar size={14} style={{ color: "#D4B06A" }} />
            {selectedMonth}
            <ChevronDown size={14} style={{ color: "#D4B06A" }} />
          </button>
          <AnimatePresence>
            {showMonthPicker && (
              <motion.div
                initial={{ opacity: 0, y: -8 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -8 }}
                style={{ position: "absolute", top: "110%", left: 0, zIndex: 50, backgroundColor: "#FFFFFF", borderRadius: "12px", border: "1px solid #F1E6E4", boxShadow: "0 8px 24px rgba(0,0,0,0.08)", overflow: "hidden" }}
              >
                {["全部", ...AVAILABLE_MONTHS].map((m) => (
                  <button
                    key={m}
                    onClick={() => { setSelectedMonth(m); setShowMonthPicker(false); }}
                    style={{
                      display: "block", width: "100%", padding: "10px 20px", textAlign: "left",
                      background: m === selectedMonth ? "#FFF0ED" : "none",
                      border: "none", cursor: "pointer", fontSize: "13px",
                      color: m === selectedMonth ? "#6B4F3F" : "#4F4F4F",
                      fontWeight: m === selectedMonth ? 600 : 400,
                      borderBottom: "1px solid #F5F0EE",
                    }}
                  >{m}</button>
                ))}
              </motion.div>
            )}
          </AnimatePresence>
        </div>
      </div>

      {/* Reports */}
      <div className="flex-1 overflow-y-auto no-scrollbar px-4 py-2 pb-8">
        {filtered.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-20" style={{ color: "#8A8A8A" }}>
            <Calendar size={40} strokeWidth={1.2} style={{ color: "#D4B06A", opacity: 0.5 }} />
            <p style={{ fontSize: "14px", marginTop: "12px" }}>暂无报告记录</p>
            <p style={{ fontSize: "12px", color: "#BBBBBB", marginTop: "4px" }}>尝试更换月份或关键词</p>
          </div>
        ) : (
          <div className="space-y-4">
            {filtered.map((report, i) => (
              <motion.div
                key={report.id}
                initial={{ opacity: 0, y: 16 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: i * 0.08 }}
                style={{
                  position: "relative",
                  backgroundColor: "#FFFFFF",
                  borderRadius: "16px",
                  padding: "20px",
                  border: "1px solid rgba(212,176,106,0.35)",
                  boxShadow: "0 2px 12px rgba(212,176,106,0.1), 0 0 0 0.5px rgba(212,176,106,0.12)",
                  overflow: "hidden",
                  cursor: "pointer",
                }}
              >
                {/* Corner line decorations on card */}
                <div style={{ position: "absolute", top: 6, left: 6, width: 16, height: 16, borderTop: "1.5px solid rgba(212,176,106,0.3)", borderLeft: "1.5px solid rgba(212,176,106,0.3)", pointerEvents: "none" }} />
                <div style={{ position: "absolute", top: 6, right: 6, width: 16, height: 16, borderTop: "1.5px solid rgba(212,176,106,0.3)", borderRight: "1.5px solid rgba(212,176,106,0.3)", pointerEvents: "none" }} />
                <div style={{ position: "absolute", bottom: 6, left: 6, width: 16, height: 16, borderBottom: "1.5px solid rgba(212,176,106,0.3)", borderLeft: "1.5px solid rgba(212,176,106,0.3)", pointerEvents: "none" }} />
                <div style={{ position: "absolute", bottom: 6, right: 6, width: 16, height: 16, borderBottom: "1.5px solid rgba(212,176,106,0.3)", borderRight: "1.5px solid rgba(212,176,106,0.3)", pointerEvents: "none" }} />
                {/* Gold sparkle decorations */}
                <div style={{ position: "absolute", top: 10, right: 12, opacity: 0.4 }}>
                  <Sparkles size={14} style={{ color: "#D4B06A" }} />
                </div>
                <div style={{ position: "absolute", bottom: 10, left: 12, opacity: 0.2 }}>
                  <Sparkles size={10} style={{ color: "#D4B06A" }} />
                </div>
                {/* Subtle gold gradient top border */}
                <div style={{ position: "absolute", top: 0, left: "15%", right: "15%", height: "2px", background: "linear-gradient(90deg, transparent, rgba(212,176,106,0.5), transparent)", borderRadius: "1px" }} />

                {/* Date */}
                <span style={{ fontSize: "12px", color: "#D4B06A", fontWeight: 500 }}>
                  {new Date(report.date).toLocaleDateString("zh-CN", { year: "numeric", month: "long", day: "numeric", weekday: "short" })}
                </span>

                {/* Title */}
                <h3 style={{ fontSize: "16px", fontWeight: 600, color: "#6B4F3F", margin: "8px 0" }}>{report.title}</h3>

                {/* Summary */}
                <p style={{ fontSize: "13px", color: "#4F4F4F", lineHeight: 1.7, marginBottom: "10px" }}>{report.summary}</p>

                {/* Highlight box */}
                <div style={{ backgroundColor: "#FFF7F5", borderRadius: "8px", padding: "10px 12px", marginBottom: "12px", borderLeft: "3px solid #D4B06A" }}>
                  <p style={{ fontSize: "12px", color: "#6B4F3F", fontWeight: 500 }}>
                    <Sparkles size={12} style={{ color: "#D4B06A", display: "inline", verticalAlign: "middle", marginRight: "4px" }} />
                    {report.highlight}
                  </p>
                </div>

                {/* AI Advice */}
                <p style={{ fontSize: "12px", color: "#8A8A8A", lineHeight: 1.6, marginBottom: "12px" }}>AI建议：{report.aiAdvice}</p>

                {/* Tags + arrow */}
                <div className="flex items-center justify-between">
                  <div className="flex gap-2 flex-wrap">
                    {report.tags.map((tag) => (
                      <span key={tag} style={{ fontSize: "11px", color: "#6B4F3F", backgroundColor: "rgba(212,176,106,0.12)", padding: "3px 10px", borderRadius: "12px", border: "0.5px solid rgba(212,176,106,0.2)" }}>{tag}</span>
                    ))}
                  </div>
                  <ChevronRight size={16} style={{ color: "#D4B06A", flexShrink: 0 }} />
                </div>
              </motion.div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}