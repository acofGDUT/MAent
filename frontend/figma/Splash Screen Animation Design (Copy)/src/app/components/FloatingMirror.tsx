import { useState, useRef, useEffect } from "react";
import { motion, AnimatePresence } from "motion/react";
import { ArrowUp, Mic, X, ChevronRight } from "lucide-react";
import type { AgentId } from "./ChatPage";
import { mainChatStore, type SharedMsg } from "./mainChatStore";
import fairyImg from "figma:asset/5d4fddad93d27d320f58453e2e5ce1f7850d2aa7.png";

// ─── Sprite Icon — fairy image with blended white bg ─────────────────────────
export function SpriteIcon({ size = 30, animated = false }: { size?: number; animated?: boolean }) {
  if (animated) {
    return (
      <motion.img
        src={fairyImg}
        alt="魔镜精灵"
        animate={{
          y: [0, -4, 0, -2, 0],
          rotate: [0, 3, 0, -2, 0],
        }}
        transition={{
          duration: 3.5,
          repeat: Infinity,
          ease: "easeInOut",
          times: [0, 0.25, 0.5, 0.75, 1],
        }}
        style={{
          width: size,
          height: size,
          objectFit: "contain",
          mixBlendMode: "multiply",
          display: "block",
          flexShrink: 0,
        }}
      />
    );
  }
  return (
    <img
      src={fairyImg}
      alt="魔镜精灵"
      style={{
        width: size,
        height: size,
        objectFit: "contain",
        mixBlendMode: "multiply",
        display: "block",
        flexShrink: 0,
      }}
    />
  );
}

/** @deprecated alias */
export function MirrorIcon({ size = 30 }: { size?: number }) {
  return <SpriteIcon size={size} />;
}

// ─── Active Task Banner ───────────────────────────────────────────────────────
interface ActiveTask {
  agentId: AgentId;
  agentName: string;
  agentColor: string;
  taskLabel: string;
  progress: number; // 0-100
}

const MOCK_TASKS: ActiveTask[] = [
  {
    agentId: "deepreport",
    agentName: "深度报告",
    agentColor: "#D4B06A",
    taskLabel: "本月深度肌肤报告已生成…",
    progress: 100,
  },
];

// ─── Mini Chat Messages ───────────────────────────────────────────────────────
// (type kept for compatibility, store is the source of truth)
interface MiniMsg {
  id: string;
  sender: "user" | "ai";
  text: string;
  time: string;
}

function storeToMini(m: SharedMsg): MiniMsg {
  return { id: m.id, sender: m.sender, text: m.imageUrl ? "[图片]" : (m.text === "__skin_analysis__" ? "已收到你的照片，正在为你进行肌肤分析…" : m.text === "__bad_photo__" ? "抱歉，这张照片不符合肌肤检测的要求哦～" : m.text), time: m.timestamp };
}

// ─── Mini Chat Sheet ──────────────────────────────────────────────────────────
function MiniChatSheet({
  onClose,
  onOpenAgent,
}: {
  onClose: () => void;
  onOpenAgent: (id: AgentId) => void;
}) {
  const [msgs, setMsgs] = useState<MiniMsg[]>(() =>
    mainChatStore.get().map(storeToMini)
  );
  const [input, setInput] = useState("");
  const [showTasks] = useState(true);
  const endRef = useRef<HTMLDivElement>(null);
  const hasInput = input.trim().length > 0;

  // Stay in sync with the shared store
  useEffect(() => {
    const unsub = mainChatStore.subscribe(() => {
      setMsgs(mainChatStore.get().map(storeToMini));
      setTimeout(() => endRef.current?.scrollIntoView({ behavior: "smooth" }), 50);
    });
    return unsub;
  }, []);

  const send = () => {
    if (!input.trim()) return;
    const now = new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    mainChatStore.add({ id: `fm-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`, sender: "user", text: input, timestamp: now });
    setInput("");
    setTimeout(() => {
      mainChatStore.add({
        id: `fm-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
        sender: "ai",
        text: "魔镜正在为你分析，请稍候…",
        timestamp: now,
      });
    }, 800);
  };

  return (
    <>
      {/* Backdrop */}
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        onClick={onClose}
        style={{ position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.32)", zIndex: 150 }}
      />

      {/* Sheet */}
      <motion.div
        initial={{ y: "100%" }}
        animate={{ y: 0 }}
        exit={{ y: "100%" }}
        transition={{ type: "spring", damping: 30, stiffness: 320 }}
        style={{
          position: "fixed", bottom: 0, left: 0, right: 0,
          height: showTasks ? "65vh" : "60vh",
          backgroundColor: "#FFFFFF",
          borderRadius: "22px 22px 0 0",
          zIndex: 151,
          display: "flex", flexDirection: "column",
          overflow: "hidden",
          boxShadow: "0 -8px 40px rgba(0,0,0,0.12)",
        }}
      >
        {/* Drag handle */}
        <motion.div
          drag="y" dragConstraints={{ top: 0 }} dragElastic={0.12}
          onDragEnd={(_, info) => { if (info.offset.y > 80) onClose(); }}
          style={{ padding: "12px 0 6px", cursor: "grab", flexShrink: 0, touchAction: "none" }}
        >
          <div style={{ width: 38, height: 4, borderRadius: 2, backgroundColor: "#DDDDDD", margin: "0 auto" }} />
        </motion.div>

        {/* Header */}
        <div style={{
          padding: "4px 16px 10px", borderBottom: "1px solid #F0F0F0",
          display: "flex", alignItems: "center", gap: "10px", flexShrink: 0,
        }}>
          <div style={{
            width: 36, height: 36, borderRadius: "50%",
            backgroundColor: "#FFFFFF",
            border: "2px solid rgba(242,196,179,0.75)",
            boxShadow: "0 2px 8px rgba(242,196,179,0.35), 0 0 0 3px rgba(242,196,179,0.12)",
            display: "flex", alignItems: "center", justifyContent: "center", flexShrink: 0,
          }}>
            <MirrorIcon size={24} />
          </div>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: "14px", fontWeight: 400, color: "#333333" }}>魔镜精灵</div>
            <div style={{ fontSize: "11px", color: "#90C4A9", marginTop: "1px" }}>● 在线</div>
          </div>
          <button onClick={onClose} style={{
            width: 28, height: 28, borderRadius: "50%", backgroundColor: "#F5F5F5",
            display: "flex", alignItems: "center", justifyContent: "center",
            border: "none", cursor: "pointer", color: "#999999",
          }}>
            <X size={14} />
          </button>
        </div>

        {/* Messages */}
        <div className="no-scrollbar" style={{
          flex: 1, overflowY: "auto", padding: "12px 16px",
          display: "flex", flexDirection: "column", gap: "10px",
        }}>
          {msgs.map((msg) => (
            <div key={msg.id} style={{
              display: "flex", justifyContent: msg.sender === "user" ? "flex-end" : "flex-start",
              alignItems: "flex-start", gap: "8px",
            }}>
              {msg.sender === "ai" && (
                <div style={{
                  width: 26, height: 26, borderRadius: "50%",
                  backgroundColor: "#FFFFFF",
                  border: "2px solid rgba(242,196,179,0.75)",
                  display: "flex", alignItems: "center", justifyContent: "center", flexShrink: 0,
                  marginTop: "2px",
                }}>
                  <MirrorIcon size={18} />
                </div>
              )}
              <div style={{
                maxWidth: msg.sender === "user" ? "78%" : "85%",
                padding: msg.sender === "user" ? "10px 16px" : "4px 2px",
                borderRadius: msg.sender === "user" ? "20px 6px 20px 20px" : "0",
                backgroundColor: msg.sender === "user" ? "#FAE8DF" : "transparent",
                color: msg.sender === "user" ? "#7A4030" : "#333333",
                fontSize: "16px", lineHeight: "1.75", wordBreak: "break-word",
              }}>
                {msg.text}
              </div>
            </div>
          ))}
          <div ref={endRef} />
        </div>

        {/* ── Active Tasks Strip ── compact horizontal pills ── */}
        {showTasks && (
          <div style={{
            flexShrink: 0,
            borderTop: "1px solid #F0F0F0",
            padding: "8px 14px 10px",
            backgroundColor: "#FAFAFA",
          }}>
            <div style={{ fontSize: "11px", color: "#AAAAAA", marginBottom: "6px", fontWeight: 500 }}>
              
            </div>
            <div
              className="no-scrollbar"
              style={{ display: "flex", gap: "8px", overflowX: "auto" }}
            >
              {MOCK_TASKS.map((task) => (
                <motion.button
                  key={task.agentId}
                  whileTap={{ scale: 0.95 }}
                  onClick={() => { onClose(); onOpenAgent(task.agentId); }}
                  style={{
                    flexShrink: 0,
                    display: "flex", alignItems: "center", gap: "6px",
                    backgroundColor: "#FFFFFF",
                    border: `1.5px solid ${task.agentColor}30`,
                    borderRadius: "999px",
                    padding: "5px 10px 5px 6px",
                    cursor: "pointer",
                  }}
                >
                  {/* mini spinning dot */}
                  <div style={{
                    width: 22, height: 22, borderRadius: "50%",
                    backgroundColor: `${task.agentColor}18`,
                    display: "flex", alignItems: "center", justifyContent: "center",
                    flexShrink: 0, position: "relative",
                  }}>
                    <motion.div
                      animate={{ rotate: 360 }}
                      transition={{ duration: 1.6, repeat: Infinity, ease: "linear" }}
                      style={{
                        position: "absolute", inset: 2,
                        borderRadius: "50%",
                        border: `2px solid ${task.agentColor}`,
                        borderTopColor: "transparent",
                      }}
                    />
                    <div style={{ width: 6, height: 6, borderRadius: "50%", backgroundColor: task.agentColor }} />
                  </div>
                  <span style={{ fontSize: "12px", fontWeight: 600, color: "#444444", whiteSpace: "nowrap" }}>
                    {task.agentName}
                  </span>
                  <span style={{ fontSize: "11px", color: task.agentColor, fontWeight: 500 }}>
                    {task.progress}%
                  </span>
                  <ChevronRight size={12} style={{ color: "#CCCCCC" }} />
                </motion.button>
              ))}
            </div>
          </div>
        )}

        {/* Input */}
        <div style={{
          padding: "8px 12px 20px", borderTop: "1px solid #F0F0F0",
          display: "flex", gap: "8px", alignItems: "center", flexShrink: 0,
          backgroundColor: "#FFFFFF",
        }}>
          <div style={{
            flex: 1, backgroundColor: "#F5F5F5", borderRadius: "20px",
            padding: "9px 14px", display: "flex", alignItems: "center",
          }}>
            <input
              value={input} onChange={(e) => setInput(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && send()}
              placeholder="问问魔镜…"
              style={{
                flex: 1, background: "none", border: "none", outline: "none",
                fontSize: "14px", color: "#333333", caretColor: "#F2C4B3",
              }}
            />
          </div>
          <motion.button
            key={hasInput ? "send" : "mic"}
            initial={{ scale: 0.8, opacity: 0 }} animate={{ scale: 1, opacity: 1 }}
            transition={{ duration: 0.15 }}
            onClick={hasInput ? send : undefined}
            style={{
              width: 38, height: 38, borderRadius: "50%",
              backgroundColor: hasInput ? "#F2C4B3" : "#EEEEEE",
              border: "none", cursor: "pointer",
              display: "flex", alignItems: "center", justifyContent: "center",
              color: hasInput ? "#FFFFFF" : "#999999", flexShrink: 0,
              boxShadow: hasInput ? "0 4px 12px rgba(242,196,179,0.5)" : "none",
            }}
          >
            {hasInput ? <ArrowUp size={18} /> : <Mic size={18} />}
          </motion.button>
        </div>
      </motion.div>
    </>
  );
}

// ─── Floating Mirror Bubble ───────────────────────────────────────────────────
export function FloatingMirror({
  visible,
  onOpenAgent,
}: {
  visible: boolean;
  onOpenAgent?: (id: AgentId) => void;
}) {
  const [isChatOpen, setIsChatOpen] = useState(false);
  const constraintsRef = useRef<HTMLDivElement>(null);

  const handleOpenAgent = (id: AgentId) => {
    setIsChatOpen(false);
    onOpenAgent?.(id);
  };

  return (
    <>
      <div ref={constraintsRef} style={{ position: "fixed", inset: 0, pointerEvents: "none", zIndex: 98 }} />

      <AnimatePresence>
        {visible && (
          <motion.div
            drag
            dragConstraints={constraintsRef}
            dragMomentum={false}
            dragElastic={0.08}
            initial={{ scale: 0, opacity: 0 }}
            animate={{ scale: isChatOpen ? 0 : 1, opacity: isChatOpen ? 0 : 1 }}
            exit={{ scale: 0, opacity: 0 }}
            transition={{ type: "spring", stiffness: 380, damping: 28 }}
            onClick={() => !isChatOpen && setIsChatOpen(true)}
            style={{
              position: "fixed", right: 16, bottom: 160, zIndex: 99,
              cursor: "pointer", touchAction: "none",
              display: "flex", alignItems: "center", justifyContent: "center",
            }}
          >
            {/* Circle button — deepened border */}
            <div style={{
              width: 56, height: 56, borderRadius: "50%",
              backgroundColor: "#FFFFFF",
              border: "2px solid rgba(242,196,179,0.75)",
              boxShadow: "0 4px 14px rgba(0,0,0,0.12), 0 0 0 3px rgba(242,196,179,0.15)",
              display: "flex", alignItems: "center", justifyContent: "center",
              overflow: "hidden",
            }}>
              {/* Floating fairy animation */}
              <motion.img
                src={fairyImg}
                alt="魔镜精灵"
                animate={{
                  y: [0, -5, 0, -3, 0],
                  rotate: [0, 2, 0, -2, 0],
                  scale: [1, 1.04, 1, 1.02, 1],
                }}
                transition={{
                  duration: 3.2,
                  repeat: Infinity,
                  ease: "easeInOut",
                  times: [0, 0.25, 0.5, 0.75, 1],
                }}
                style={{
                  width: 46, height: 46,
                  objectFit: "contain",
                  display: "block",
                }}
              />
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      <AnimatePresence>
        {isChatOpen && (
          <MiniChatSheet onClose={() => setIsChatOpen(false)} onOpenAgent={handleOpenAgent} />
        )}
      </AnimatePresence>
    </>
  );
}