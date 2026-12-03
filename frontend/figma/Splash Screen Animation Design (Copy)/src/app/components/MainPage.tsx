import { useState, useRef, useCallback, useEffect } from "react";
import {
  Search,
  Wifi,
  Battery,
  Sparkles,
  FlaskConical,
  CalendarDays,
  Microscope,
  Pin,
  Trash2,
  X,
  ChevronRight,
  FileText,
  Settings,
} from "lucide-react";
import { motion, AnimatePresence } from "motion/react";
import { ChatPage, AgentId } from "./ChatPage";
import { SkinReportPage } from "./SkinReportPage";
import { SkincareAdvicePage } from "./SkincareAdvicePage";
import { SkinDiaryPage } from "./SkinDiaryPage";
import { DeepReportPage } from "./DeepReportPage";
import { CapsuleNav, ALL_FEATURES, type Feature } from "./FeatureLauncher";
import { SpriteIcon } from "./FloatingMirror";
import { MagicEntranceEffect } from "./MagicEntranceEffect";
import { MirrorTexture } from "./MirrorTexture";
import fairyImg from "figma:asset/5d4fddad93d27d320f58453e2e5ce1f7850d2aa7.png";

type ViewType = "home" | "chat" | "skinReport" | "skincareAdvice" | "skinDiary" | "deepReport";

// ─── Agent definitions ────────────────────────────────────────────────────────
interface Agent {
  id: AgentId;
  name: string;
  role: string;
  lastMessage: string;
  time: string;
  unread?: number;
  iconColor: string;
  iconBg: string;
  Icon: React.FC<{ size?: number; strokeWidth?: number }>;
  isRunning?: boolean;
}

const MAIN_AGENT: Agent = {
  id: "main",
  name: "魔镜精灵",
  role: "专属AI肌肤魔法师",
  lastMessage: "已将「毛孔破译」和「成分检测」任务发给专属助手 ✨",
  time: "11:26",
  unread: 2,
  iconColor: "#F2C4B3",
  iconBg: "rgba(242,196,179,0.18)",
  // Placeholder – the main agent always renders SpriteIcon in the UI
  Icon: () => null as unknown as React.ReactElement,
};

const INITIAL_SUB_AGENTS: Agent[] = [
  {
    id: "deepreport",
    name: "深层破译",
    role: "定期生成肌肤深度魔法分析",
    lastMessage: "本月魔法档案已生成，点击查看秘典",
    time: "周一",
    unread: 0,
    iconColor: "#D4B06A",
    iconBg: "rgba(212,176,106,0.15)",
    Icon: FileText,
    isRunning: false,
  },
  {
    id: "device",
    name: "设备管理",
    role: "调节魔镜亮度和音量",
    lastMessage: "可调节亮度、色温、音量等魔镜设置",
    time: "周一",
    unread: 0,
    iconColor: "#7CBFD4",
    iconBg: "rgba(124,191,212,0.15)",
    Icon: Settings,
    isRunning: false,
  },
];

const ALL_AGENTS = [MAIN_AGENT, ...INITIAL_SUB_AGENTS];

const DEFAULT_SHORTCUTS = [
  ALL_FEATURES.find((f) => f.id === "skin-analysis")!,
  ALL_FEATURES.find((f) => f.id === "photo-scan")!,
  ALL_FEATURES.find((f) => f.id === "calendar")!,
];

// ─── Main Page ────────────────────────────────────────────────────────────────
interface MainPageProps {
  onMainChatExit?: () => void;
  requestedAgent?: AgentId | null;
  onRequestedAgentHandled?: () => void;
  onNavigateAway?: () => void;
  onNavigateHome?: () => void;
  onSwitchTab?: (tab: "chat" | "diary" | "profile") => void;
}

export function MainPage({ onMainChatExit, requestedAgent, onRequestedAgentHandled, onNavigateAway, onNavigateHome, onSwitchTab }: MainPageProps) {
  const [currentView, setCurrentView] = useState<ViewType>("home");
  const [prevView, setPrevView] = useState<ViewType>("home");
  const [chatAgentId, setChatAgentId] = useState<AgentId>("main");
  const [subAgents, setSubAgents] = useState<Agent[]>(INITIAL_SUB_AGENTS);
  const [pinnedIds, setPinnedIds] = useState<AgentId[]>([]);
  const [shortcuts, setShortcuts] = useState<Feature[]>(DEFAULT_SHORTCUTS);
  const [showSearch, setShowSearch] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [isFirstMount] = useState(() => {
    if (!(window as any).__mainPageMounted) {
      (window as any).__mainPageMounted = true;
      return true;
    }
    return false;
  });

  const listRef = useRef<HTMLDivElement>(null);
  const lastTapRef = useRef(0);

  useEffect(() => {
    if (requestedAgent) {
      setChatAgentId(requestedAgent);
      setPrevView("home");
      setCurrentView("chat");
      onRequestedAgentHandled?.();
    }
  }, [requestedAgent]);

  useEffect(() => {
    if (currentView === "home") {
      onNavigateHome?.();
    } else {
      onNavigateAway?.();
    }
  }, [currentView]);

  const handleHeaderDoubleTap = () => {
    const now = Date.now();
    if (now - lastTapRef.current < 320) {
      listRef.current?.scrollTo({ top: 0, behavior: "smooth" });
    }
    lastTapRef.current = now;
  };

  const navigateTo = (view: ViewType) => { setPrevView(currentView); setCurrentView(view); };
  const navigateBack = () => { setCurrentView(prevView); setPrevView("home"); };
  const handleMainChatBack = () => { onMainChatExit?.(); navigateBack(); };
  const openChat = (agentId: AgentId) => {
    if (agentId === "deepreport") {
      navigateTo("deepReport");
    } else {
      setChatAgentId(agentId);
      navigateTo("chat");
    }
  };
  const openMainAgent = () => { setChatAgentId("main"); navigateTo("chat"); };

  const handleDelete = useCallback((id: AgentId) => {
    setSubAgents((p) => p.filter((a) => a.id !== id));
    setPinnedIds((p) => p.filter((pid) => pid !== id));
  }, []);
  const handlePin = useCallback((id: AgentId) => {
    setPinnedIds((p) => p.includes(id) ? p.filter((x) => x !== id) : [...p, id]);
  }, []);
  const handleShortcutTap = (f: Feature) => {
    setShortcuts((p) => [f, ...p.filter((s) => s.id !== f.id)].slice(0, 3));
    if (f.id === "skin-analysis") navigateTo("skinReport");
    else if (["wiki", "article", "advisor", "ingredient-check"].includes(f.id)) navigateTo("skincareAdvice");
    else if (["diary", "tracking", "history", "calendar"].includes(f.id)) navigateTo("skinDiary");
  };

  const sortedSubs = [
    ...pinnedIds.map((pid) => subAgents.find((a) => a.id === pid)).filter(Boolean) as Agent[],
    ...subAgents.filter((a) => !pinnedIds.includes(a.id)),
  ];

  // Search results
  const searchResults = searchQuery.trim()
    ? ALL_AGENTS.filter(
        (a) =>
          a.name.includes(searchQuery) ||
          a.role.includes(searchQuery) ||
          a.lastMessage.includes(searchQuery)
      )
    : ALL_AGENTS;

  // ── Sub-page routing ──
  if (currentView === "chat")
    return (
      <ChatPage
        onBack={chatAgentId === "main" ? handleMainChatBack : navigateBack}
        onViewReport={() => navigateTo("skinReport")}
        agentId={chatAgentId}
      />
    );
  if (currentView === "skinReport")
    return <SkinReportPage onBack={navigateBack} onViewAdvice={() => navigateTo("skincareAdvice")} />;
  if (currentView === "skincareAdvice") return <SkincareAdvicePage onBack={navigateBack} />;
  if (currentView === "skinDiary") return <SkinDiaryPage onBack={navigateBack} />;
  if (currentView === "deepReport") return <DeepReportPage onBack={navigateBack} />;

  // ── Home ──
  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#FFFFFF", position: "relative", overflow: "hidden" }}>
      {/* ── Mirror Texture Background ── */}
      <MirrorTexture />

      {/* ── Magic Entrance Effect (burst + ambient sparkles) ── */}
      <MagicEntranceEffect triggered={isFirstMount} />

      {/* ── Page Corner Line Decorations ── */}
      <div style={{ position: "absolute", top: 8, left: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 8, right: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, left: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, right: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      
      {/* ── Gold Sparkle Stars ── */}
      <motion.div 
        style={{ position: "absolute", top: 60, right: 14, zIndex: 5, pointerEvents: "none" }} 
        animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.85, 1.15, 0.85] }} 
        transition={{ duration: 3.5, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={10} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div 
        style={{ position: "absolute", top: 180, left: 10, zIndex: 5, pointerEvents: "none" }} 
        animate={{ opacity: [0.15, 0.55, 0.15], scale: [0.9, 1.1, 0.9] }} 
        transition={{ duration: 4, delay: 1.2, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={8} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div 
        style={{ position: "absolute", bottom: 140, right: 18, zIndex: 5, pointerEvents: "none" }} 
        animate={{ opacity: [0.2, 0.6, 0.2], scale: [0.8, 1.12, 0.8] }} 
        transition={{ duration: 3, delay: 0.6, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={9} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div 
        style={{ position: "absolute", top: 320, right: 30, zIndex: 5, pointerEvents: "none" }} 
        animate={{ opacity: [0.15, 0.5, 0.15], scale: [0.9, 1.15, 0.9] }} 
        transition={{ duration: 3.8, delay: 2, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={7} style={{ color: "#D4B06A" }} />
      </motion.div>

      {/* ── Status bar ── */}
      <div className="px-5 pt-3 pb-1 flex justify-between items-center" style={{ backgroundColor: "#FFFFFF" }}>
        <span style={{ fontSize: "13px", fontWeight: 500, color: "#6B4F3F" }}>11:26</span>
        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1 px-2 py-0.5 rounded-full" style={{ backgroundColor: "rgba(144,196,169,0.14)" }}>
            <span className="w-1.5 h-1.5 rounded-full" style={{ backgroundColor: "#90C4A9", flexShrink: 0 }} />
            <span style={{ fontSize: "11px", color: "#5BA88A", fontWeight: 500 }}>魔镜</span>
            <span style={{ fontSize: "11px", color: "#F2C4B3", fontWeight: 600 }}>79%</span>
          </div>
          <Wifi size={14} style={{ color: "#333333" }} />
          <Battery size={14} style={{ color: "#333333" }} />
        </div>
      </div>

      {/* ── Title Bar with Search ── */}
      <div className="px-5 py-3 flex items-center justify-between" style={{ backgroundColor: "#FFFFFF", borderBottom: "1px solid #F1E6E4" }}>
        <button
          onClick={() => setShowSearch(true)}
          className="p-2 -ml-2 rounded-full transition-colors active:scale-95"
          style={{ color: "#666666" }}
        >
          <Search size={20} strokeWidth={2} />
        </button>
        <div className="flex items-center gap-1.5">
          <motion.div
            animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.8, 1.1, 0.8] }}
            transition={{ duration: 2.5, repeat: Infinity, ease: "easeInOut" }}
          >
            <Sparkles size={12} style={{ color: "#D4B06A" }} />
          </motion.div>
          <h1 style={{ fontSize: "18px", fontWeight: 600, color: "#2B2B2B", letterSpacing: "0.06em", fontFamily: "'Noto Serif SC', serif" }}>对话</h1>
          <motion.div
            animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.8, 1.1, 0.8] }}
            transition={{ duration: 2.5, delay: 1, repeat: Infinity, ease: "easeInOut" }}
          >
            <Sparkles size={12} style={{ color: "#D4B06A" }} />
          </motion.div>
        </div>
        <div style={{ width: 40 }} /> {/* Placeholder for balance */}
      </div>

      {/* ── Scrollable chat list ── */}
      <div ref={listRef} className="flex-1 overflow-y-auto no-scrollbar pb-20" style={{ backgroundColor: "#FFFFFF" }}>

        {/* ── Main Agent (魔镜精灵) ── */}
        <motion.div 
          initial={isFirstMount ? { opacity: 0, x: 200, scale: 0.8 } : false}
          animate={isFirstMount ? { opacity: 1, x: 0, scale: 1 } : undefined}
          transition={isFirstMount ? { duration: 0.7, ease: [0.25, 0.8, 0.25, 1], delay: 0.2 } : undefined}
          style={{ marginTop: "0px", marginBottom: "0px" }}
        >
          <motion.button
            whileTap={{ backgroundColor: "#FFE8E0" }}
            onClick={() => openChat("main")}
            style={{
              width: "100%", padding: "18px 16px",
              display: "flex", alignItems: "center", gap: "14px",
              backgroundColor: "#FFF6F4", border: "none",
              borderBottom: "1px solid #F1E6E4",
              cursor: "pointer", textAlign: "left",
              borderRadius: "0px",
            }}
          >
            {/* Avatar with unread badge on top-right */}
            <div style={{ flexShrink: 0, position: "relative" }}>
              <div style={{
                width: 52, height: 52, borderRadius: "50%",
                backgroundColor: "#FFFFFF",
                border: "2px solid rgba(242,196,179,0.6)",
                display: "flex", alignItems: "center", justifyContent: "center",
                overflow: "hidden",
              }}>
                <SpriteIcon size={44} animated />
              </div>
              {/* Unread badge - top right */}
              {(MAIN_AGENT.unread ?? 0) > 0 && (
                <span style={{
                  position: "absolute", top: -5, right: -5,
                  width: 20, height: 20, minWidth: 20, borderRadius: "50%",
                  backgroundColor: "#90C4A9", fontSize: "11px", fontWeight: 700,
                  color: "#FFFFFF", display: "flex", alignItems: "center", justifyContent: "center",
                  border: "2px solid #FFF5F2",
                }}>{MAIN_AGENT.unread}</span>
              )}
            </div>

            {/* Text content */}
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ fontSize: "16px", fontWeight: 500, color: "#2B2B2B", marginBottom: "2px" }}>
                {MAIN_AGENT.name}
              </div>
              <div style={{ fontSize: "14px", color: "#999999", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>
                {MAIN_AGENT.lastMessage}
              </div>
            </div>

            {/* Time */}
            <span style={{ fontSize: "13px", color: "#CCCCCC", flexShrink: 0 }}>{MAIN_AGENT.time}</span>
            <ChevronRight size={20} style={{ color: "#CCCCCC", flexShrink: 0 }} />
          </motion.button>
        </motion.div>

        {/* ── Sub Agents (Deep Report + Device Management) ─ */}
        <AnimatePresence initial={false}>
          {sortedSubs.map((agent, index) => (
            <motion.div
              key={agent.id}
              initial={isFirstMount ? { opacity: 0, y: 40 } : false}
              animate={isFirstMount ? { opacity: 1, y: 0 } : undefined}
              exit={{ opacity: 0, height: 0 }}
              transition={isFirstMount ? { duration: 0.5, delay: 0.3 + index * 0.1, ease: [0.25, 0.8, 0.25, 1] } : undefined}
              style={{ marginTop: index === 0 ? "0px" : "0px" }}
            >
              <SwipeableRow
                agent={agent}
                isPinned={pinnedIds.includes(agent.id)}
                isLast={index === sortedSubs.length - 1}
                onClick={() => openChat(agent.id)}
                onPin={() => handlePin(agent.id)}
                onDelete={() => handleDelete(agent.id)}
              />
            </motion.div>
          ))}
        </AnimatePresence>
      </div>

      {/* Search overlay */}
      <AnimatePresence>
        {showSearch && (
          <SearchOverlay
            agents={searchResults}
            query={searchQuery}
            onQueryChange={setSearchQuery}
            onClose={() => { setShowSearch(false); setSearchQuery(''); }}
            onOpenAgent={(id) => { setShowSearch(false); setSearchQuery(''); openChat(id); }}
          />
        )}
      </AnimatePresence>
    </div>
  );
}

// ─── Search Overlay ──────────────────────────────────────────────────────────
function SearchOverlay({
  agents, query, onQueryChange, onClose, onOpenAgent,
}: {
  agents: Agent[];
  query: string;
  onQueryChange: (q: string) => void;
  onClose: () => void;
  onOpenAgent: (id: AgentId) => void;
}) {
  const inputRef = useRef<HTMLInputElement>(null);
  useEffect(() => { setTimeout(() => inputRef.current?.focus(), 80); }, []);

  return (
    <motion.div
      initial={{ opacity: 0, y: -16 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -16 }}
      transition={{ duration: 0.2 }}
      style={{
        position: "fixed", inset: 0, backgroundColor: "#FFFFFF",
        zIndex: 200, display: "flex", flexDirection: "column",
      }}
    >
      {/* Search bar */}
      <div style={{ padding: "56px 16px 12px", display: "flex", alignItems: "center", gap: "10px" }}>
        <div style={{
          flex: 1, display: "flex", alignItems: "center", gap: "8px",
          backgroundColor: "#F5F5F5", borderRadius: "12px", padding: "10px 14px",
        }}>
          <Search size={16} style={{ color: "#AAAAAA", flexShrink: 0 }} />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => onQueryChange(e.target.value)}
            placeholder="搜索助手或消息…"
            style={{
              flex: 1, background: "none", border: "none", outline: "none",
              fontSize: "15px", color: "#333333", caretColor: "#F2C4B3",
            }}
          />
          {query && (
            <button onClick={() => onQueryChange("")} style={{ color: "#BBBBBB", background: "none", border: "none", cursor: "pointer", padding: 0 }}>
              <X size={14} />
            </button>
          )}
        </div>
        <button
          onClick={onClose}
          style={{ fontSize: "15px", fontWeight: 500, color: "#F2C4B3", background: "none", border: "none", cursor: "pointer", padding: "0 4px" }}
        >取消</button>
      </div>

      {/* Results */}
      <div className="flex-1 overflow-y-auto no-scrollbar px-4">
        {agents.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-16" style={{ color: "#CCCCCC" }}>
            <Search size={36} strokeWidth={1.5} />
            <p style={{ fontSize: "14px", marginTop: "12px" }}>没有找到相关结果</p>
          </div>
        ) : (
          <>
            {!query && (
              <p style={{ fontSize: "12px", color: "#AAAAAA", padding: "4px 0 8px", fontWeight: 500 }}>全部助手</p>
            )}
            {query && (
              <p style={{ fontSize: "12px", color: "#AAAAAA", padding: "4px 0 8px" }}>
                找到 {agents.length} 个结果
              </p>
            )}
            {agents.map((agent) => (
              <motion.button
                key={agent.id}
                whileTap={{ backgroundColor: "#F9F9F9" }}
                onClick={() => onOpenAgent(agent.id)}
                style={{
                  width: "100%", display: "flex", alignItems: "center", gap: "12px",
                  padding: "12px 0", backgroundColor: "transparent", border: "none",
                  cursor: "pointer", borderBottom: "1px solid #F5F5F5", textAlign: "left",
                }}
              >
                {/* Avatar */}
                <div style={{
                  width: 44, height: 44, borderRadius: "50%", flexShrink: 0,
                  background: "#FFF8F5",
                  border: "1px solid rgba(242,196,179,0.3)",
                  display: "flex", alignItems: "center", justifyContent: "center",
                  overflow: "hidden",
                }}>
                  {agent.id === "main"
                    ? <img src={fairyImg} alt="魔镜精灵" style={{ width: 36, height: 36, objectFit: "contain", mixBlendMode: "multiply" }} />
                    : <agent.Icon size={20} strokeWidth={1.8} style={{ color: agent.iconColor }} />
                  }
                </div>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-0.5">
                    <span style={{ fontSize: "15px", fontWeight: 400, color: "#222" }}>{agent.name}</span>
                    {agent.isRunning && (
                      <span style={{ fontSize: "10px", color: agent.iconColor, backgroundColor: agent.iconBg, padding: "1px 6px", borderRadius: "999px", fontWeight: 600 }}>
                        运行中
                      </span>
                    )}
                  </div>
                  <p className="truncate" style={{ fontSize: "13px", color: "#999999" }}>
                    {query ? agent.lastMessage : agent.role}
                  </p>
                </div>
                <span style={{ fontSize: "12px", color: "#CCCCCC", flexShrink: 0 }}>{agent.time}</span>
              </motion.button>
            ))}
          </>
        )}
      </div>
    </motion.div>
  );
}

// ─── Swipeable Row (豆包 style) ───────────────────────────────────────────────
const ACTION_W = 112; // 56px × 2 buttons

function SwipeableRow({
  agent, isPinned, isLast, onClick, onPin, onDelete,
}: {
  agent: Agent; isPinned: boolean; isLast: boolean;
  onClick: () => void; onPin: () => void; onDelete: () => void;
}) {
  const [offsetX, setOffsetX] = useState(0);
  const dragging = useRef(false);
  const startX = useRef(0);
  const startOff = useRef(0);

  const snap = (val: number) => setOffsetX(val < -ACTION_W / 2 ? -ACTION_W : 0);

  // Touch
  const onTouchStart = (e: React.TouchEvent) => {
    startX.current = e.touches[0].clientX;
    startOff.current = offsetX;
    dragging.current = true;
  };
  const onTouchMove = (e: React.TouchEvent) => {
    if (!dragging.current) return;
    const dx = e.touches[0].clientX - startX.current;
    setOffsetX(Math.max(-ACTION_W, Math.min(0, startOff.current + dx)));
  };
  const onTouchEnd = () => { dragging.current = false; snap(offsetX); };

  // Mouse (desktop)
  const onMouseDown = (e: React.MouseEvent) => {
    startX.current = e.clientX;
    startOff.current = offsetX;
    dragging.current = true;
    e.preventDefault();
    const onMove = (ev: MouseEvent) => {
      if (!dragging.current) return;
      setOffsetX(Math.max(-ACTION_W, Math.min(0, startOff.current + (ev.clientX - startX.current))));
    };
    const onUp = () => {
      dragging.current = false;
      setOffsetX((cur) => (cur < -ACTION_W / 2 ? -ACTION_W : 0));
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    };
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  };

  const handleClick = () => {
    if (offsetX < -8) { setOffsetX(0); } else { onClick(); }
  };

  return (
    <div style={{ marginBottom: "0px" }}>
      <div style={{ position: "relative", overflow: "hidden", borderRadius: "0px" }}>
        {/* ── Action buttons (豆包 style: compact side-by-side icons) ── */}
        <div style={{
          position: "absolute", right: 0, top: 0, bottom: 0,
          width: ACTION_W, display: "flex",
        }}>
          {/* Pin */}
          <button
            onClick={() => { onPin(); setOffsetX(0); }}
            style={{
              width: 56, flexShrink: 0, border: "none", cursor: "pointer",
              backgroundColor: isPinned ? "#7CBFD4" : "#90C4A9",
              display: "flex", flexDirection: "column",
              alignItems: "center", justifyContent: "center", gap: "4px",
            }}
          >
            <Pin size={18} style={{ color: "#FFFFFF" }} strokeWidth={2} />
            <span style={{ fontSize: "11px", color: "#FFFFFF", fontWeight: 500 }}>
              {isPinned ? "取消" : "置顶"}
            </span>
          </button>
          {/* Delete */}
          <button
            onClick={onDelete}
            style={{
              width: 56, flexShrink: 0, border: "none", cursor: "pointer",
              backgroundColor: "#F5A6A6",
              display: "flex", flexDirection: "column",
              alignItems: "center", justifyContent: "center", gap: "4px",
              borderRadius: "0 0 0 0",
            }}
          >
            <Trash2 size={18} style={{ color: "#FFFFFF" }} strokeWidth={2} />
            <span style={{ fontSize: "11px", color: "#FFFFFF", fontWeight: 500 }}>删除</span>
          </button>
        </div>

        {/* ── Row content ── */}
        <div
          onTouchStart={onTouchStart}
          onTouchMove={onTouchMove}
          onTouchEnd={onTouchEnd}
          onMouseDown={onMouseDown}
          onClick={handleClick}
          style={{
            transform: `translateX(${offsetX}px)`,
            transition: dragging.current ? undefined : "transform 0.22s cubic-bezier(0.25,1,0.5,1)",
            backgroundColor: "#FFFFFF",
            border: "none",
            borderTop: "1px solid #F1E6E4",
            borderBottom: isLast ? "1px solid #F1E6E4" : "none",
            borderRadius: "0px",
            display: "flex", alignItems: "center", gap: "14px",
            padding: "18px 16px",
            cursor: "pointer", userSelect: "none", position: "relative",
          }}
        >
          {/* Avatar with optional running ring */}
          <div style={{ position: "relative", flexShrink: 0 }}>
            <div
              style={{
                width: 44, height: 44, borderRadius: "50%",
                backgroundColor: agent.iconBg,
                border: "2px solid rgba(212,176,106,0.4)",
                display: "flex", alignItems: "center", justifyContent: "center",
                boxShadow: "0 2px 6px rgba(123,184,212,0.25)",
              }}
            >
              <agent.Icon size={20} strokeWidth={1.8} style={{ color: agent.iconColor }} />
            </div>
            {agent.isRunning && (
              <svg width="48" height="48" viewBox="0 0 48 48"
                style={{ position: "absolute", inset: -2, pointerEvents: "none" }}>
                <circle cx="24" cy="24" r="22" fill="none" stroke="#EEEEEE" strokeWidth="2" />
                <motion.circle
                  cx="24" cy="24" r="22" fill="none"
                  stroke={agent.iconColor} strokeWidth="2.5"
                  strokeLinecap="round" strokeDasharray="28 100"
                  animate={{ rotate: [0, 360] }}
                  transition={{ duration: 1.8, repeat: Infinity, ease: "linear" }}
                  style={{ originX: "24px", originY: "24px" }}
                />
              </svg>
            )}
          </div>

          {/* Text content */}
          <div className="flex-1 min-w-0">
            <div style={{ fontSize: "16px", fontWeight: 500, color: "#2B2B2B", marginBottom: "2px" }}>
              {agent.name}
            </div>
            <div style={{ fontSize: "14px", color: "#999999", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>
              {agent.lastMessage}
            </div>
          </div>

          {/* Time */}
          <span style={{ fontSize: "13px", color: "#CCCCCC", flexShrink: 0 }}>{agent.time}</span>
          <ChevronRight size={20} style={{ color: "#CCCCCC", flexShrink: 0 }} />
        </div>
      </div>
    </div>
  );
}