import { motion } from "motion/react";
import { Sparkles, Wifi, Lock, Info, ChevronRight } from "lucide-react";
import { useState, useEffect } from "react";

// ── Decorative Components ──
function CornerLineDecor() {
  return (
    <>
      <div style={{ position: "absolute", top: -1, left: -1, width: 20, height: 20, borderTop: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none" }} />
      <div style={{ position: "absolute", top: -1, right: -1, width: 20, height: 20, borderTop: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none" }} />
      <div style={{ position: "absolute", bottom: -1, left: -1, width: 20, height: 20, borderBottom: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none" }} />
      <div style={{ position: "absolute", bottom: -1, right: -1, width: 20, height: 20, borderBottom: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none" }} />
      <div style={{ position: "absolute", top: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: "#D4B06A", pointerEvents: "none" }} />
      <div style={{ position: "absolute", bottom: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: "#D4B06A", pointerEvents: "none" }} />
    </>
  );
}

function GoldSparkles() {
  return (
    <>
      <motion.div
        style={{ position: "absolute", top: 12, right: 12, zIndex: 3, pointerEvents: "none" }}
        animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.85, 1.15, 0.85] }}
        transition={{ duration: 2.5, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={10} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div
        style={{ position: "absolute", bottom: 16, left: 14, zIndex: 3, pointerEvents: "none" }}
        animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.9, 1.1, 0.9] }}
        transition={{ duration: 3, delay: 1, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={8} style={{ color: "#D4B06A" }} />
      </motion.div>
    </>
  );
}

// ── Mock WiFi List Screenshot ──
function WifiListMock() {
  return (
    <div style={{
      backgroundColor: "#F2F2F7",
      borderRadius: "12px",
      overflow: "hidden",
      border: "1px solid #E5E5EA",
    }}>
      {/* Header */}
      <div style={{
        padding: "10px 16px 8px",
        fontSize: "12px",
        color: "#8E8E93",
        fontWeight: 500,
        textTransform: "uppercase",
        letterSpacing: "0.02em",
      }}>
        网络
      </div>

      {/* WiFi item - 魔镜 (highlighted) */}
      <div style={{
        backgroundColor: "#FFFFFF",
        padding: "12px 16px",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        borderBottom: "0.5px solid #E5E5EA",
      }}>
        <div style={{ display: "flex", alignItems: "center", gap: "12px" }}>
          <span style={{ fontSize: "17px", color: "#000000", fontWeight: 400, fontFamily: "Roboto, sans-serif" }}>
            魔镜
          </span>
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <Lock size={14} style={{ color: "#8E8E93" }} />
          <Wifi size={16} style={{ color: "#007AFF" }} />
          <Info size={18} style={{ color: "#007AFF" }} />
        </div>
      </div>

      {/* Other WiFi items (dimmed) */}
      <div style={{
        backgroundColor: "#FFFFFF",
        padding: "12px 16px",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        borderBottom: "0.5px solid #E5E5EA",
        opacity: 0.5,
      }}>
        <span style={{ fontSize: "17px", color: "#000000", fontWeight: 400, fontFamily: "Roboto, sans-serif" }}>
          HomeWiFi_5G
        </span>
        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <Lock size={14} style={{ color: "#8E8E93" }} />
          <Wifi size={16} style={{ color: "#8E8E93" }} />
          <Info size={18} style={{ color: "#007AFF" }} />
        </div>
      </div>

      <div style={{
        backgroundColor: "#FFFFFF",
        padding: "12px 16px",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        opacity: 0.5,
      }}>
        <span style={{ fontSize: "17px", color: "#000000", fontWeight: 400, fontFamily: "Roboto, sans-serif" }}>
          Office_Network
        </span>
        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <Lock size={14} style={{ color: "#8E8E93" }} />
          <Wifi size={16} style={{ color: "#8E8E93" }} />
          <Info size={18} style={{ color: "#007AFF" }} />
        </div>
      </div>
    </div>
  );
}

// ── Hotspot Reminder Dialog ──
interface HotspotReminderDialogProps {
  onConfirm: () => void;
  onClose: () => void;
}

export function HotspotReminderDialog({ onConfirm, onClose }: HotspotReminderDialogProps) {
  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      transition={{ duration: 0.2 }}
      style={{
        position: "fixed",
        inset: 0,
        backgroundColor: "rgba(0,0,0,0.6)",
        zIndex: 300,
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: "24px",
      }}
      onClick={onClose}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0, y: 20 }}
        animate={{ scale: 1, opacity: 1, y: 0 }}
        exit={{ scale: 0.9, opacity: 0, y: 20 }}
        transition={{ duration: 0.3, ease: [0.25, 0.8, 0.25, 1] }}
        onClick={(e) => e.stopPropagation()}
        style={{
          position: "relative",
          width: "100%",
          maxWidth: "400px",
          maxHeight: "85vh",
          overflowY: "auto",
          backgroundColor: "#FFF6F4",
          borderRadius: "20px",
          padding: "32px 24px 24px",
          boxShadow: "0 8px 32px rgba(0,0,0,0.15)",
        }}
      >
        <CornerLineDecor />
        <GoldSparkles />

        {/* Title */}
        <div style={{ textAlign: "center", marginBottom: "20px" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: "8px", marginBottom: "12px" }}>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
            <h2 style={{ fontSize: "20px", fontWeight: 600, color: "#2B2B2B" }}>
              连接魔镜热点
            </h2>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
          </div>
          <p style={{ fontSize: "14px", color: "#666666", lineHeight: "1.6" }}>
            请先连接魔镜的WiFi热点，再进行配网
          </p>
        </div>

        {/* Instructions */}
        <div style={{ 
          backgroundColor: "#FFFFFF", 
          borderRadius: "12px", 
          padding: "20px", 
          marginBottom: "16px",
          border: "1px solid #F1E6E4"
        }}>
          <div style={{ fontSize: "14px", color: "#2B2B2B", marginBottom: "12px", fontWeight: 500 }}>
            请按以下步骤操作:
          </div>
          
          <div style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
            <div style={{ display: "flex", alignItems: "flex-start", gap: "12px" }}>
              <div style={{ 
                minWidth: "24px", height: "24px", borderRadius: "50%", 
                backgroundColor: "#F3CFCB",
                display: "flex", alignItems: "center", justifyContent: "center",
                fontSize: "12px", fontWeight: 600, color: "#2B2B2B"
              }}>1</div>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: "14px", color: "#2B2B2B", marginBottom: "2px" }}>
                  打开手机 <span style={{ fontWeight: 600 }}>【设置】</span>
                </div>
              </div>
            </div>

            <div style={{ display: "flex", alignItems: "flex-start", gap: "12px" }}>
              <div style={{ 
                minWidth: "24px", height: "24px", borderRadius: "50%", 
                backgroundColor: "#F3CFCB",
                display: "flex", alignItems: "center", justifyContent: "center",
                fontSize: "12px", fontWeight: 600, color: "#2B2B2B"
              }}>2</div>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: "14px", color: "#2B2B2B", marginBottom: "2px" }}>
                  进入 <span style={{ fontWeight: 600 }}>【WiFi】</span>
                </div>
              </div>
            </div>

            <div style={{ display: "flex", alignItems: "flex-start", gap: "12px" }}>
              <div style={{ 
                minWidth: "24px", height: "24px", borderRadius: "50%", 
                backgroundColor: "#F3CFCB",
                display: "flex", alignItems: "center", justifyContent: "center",
                fontSize: "12px", fontWeight: 600, color: "#2B2B2B"
              }}>3</div>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: "14px", color: "#2B2B2B", marginBottom: "2px" }}>
                  找到并连接热点 <span style={{ fontWeight: 600, color: "#D4B06A" }}>"魔镜"</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* WiFi list mock screenshot */}
        <div style={{ marginBottom: "20px" }}>
          <WifiListMock />
        </div>

        {/* Confirm button */}
        <button
          onClick={onConfirm}
          style={{
            width: "100%",
            padding: "14px",
            backgroundColor: "#F3CFCB",
            color: "#2B2B2B",
            fontSize: "16px",
            fontWeight: 500,
            border: "2px solid rgba(212,176,106,0.3)",
            borderRadius: "8px",
            cursor: "pointer",
            boxShadow: "0 2px 8px rgba(212,176,106,0.25), inset 0 1px 0 rgba(255,255,255,0.5)",
            transition: "all 0.2s",
          }}
          onMouseDown={(e) => { e.currentTarget.style.transform = "scale(0.98)"; }}
          onMouseUp={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
          onMouseLeave={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
        >
          我已连上魔镜热点
        </button>

        <div style={{ 
          textAlign: "center", 
          marginTop: "12px", 
          fontSize: "12px", 
          color: "#999999",
          lineHeight: "1.5"
        }}>
          连接后魔镜将搜索附近WiFi网络
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── Hotspot Connection Check Dialog (not connected) ──
interface HotspotCheckDialogProps {
  onRetry: () => void;
  onClose: () => void;
}

export function HotspotCheckDialog({ onRetry, onClose }: HotspotCheckDialogProps) {
  const [isChecking, setIsChecking] = useState(true);

  useEffect(() => {
    const timer = setTimeout(() => {
      setIsChecking(false);
    }, 2000);
    return () => clearTimeout(timer);
  }, []);

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      transition={{ duration: 0.2 }}
      style={{
        position: "fixed",
        inset: 0,
        backgroundColor: "rgba(0,0,0,0.6)",
        zIndex: 300,
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: "24px",
      }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0, y: 20 }}
        animate={{ scale: 1, opacity: 1, y: 0 }}
        exit={{ scale: 0.9, opacity: 0, y: 20 }}
        transition={{ duration: 0.3, ease: [0.25, 0.8, 0.25, 1] }}
        style={{
          position: "relative",
          width: "100%",
          maxWidth: "400px",
          backgroundColor: "#FFF6F4",
          borderRadius: "20px",
          padding: "32px 24px 24px",
          boxShadow: "0 8px 32px rgba(0,0,0,0.15)",
        }}
      >
        <CornerLineDecor />
        <GoldSparkles />

        {isChecking ? (
          <div style={{ textAlign: "center", padding: "20px 0" }}>
            <motion.div
              animate={{ rotate: 360 }}
              transition={{ duration: 1.5, repeat: Infinity, ease: "linear" }}
              style={{ display: "inline-block", marginBottom: "16px" }}
            >
              <Wifi size={48} style={{ color: "#F3CFCB" }} />
            </motion.div>
            <div style={{ fontSize: "16px", fontWeight: 500, color: "#2B2B2B", marginBottom: "8px" }}>
              正在检测连接...
            </div>
            <div style={{ fontSize: "14px", color: "#999999" }}>
              请稍候片刻
            </div>
          </div>
        ) : (
          <>
            <div style={{ textAlign: "center", marginBottom: "24px" }}>
              <div style={{ 
                width: 56, height: 56, borderRadius: "50%",
                backgroundColor: "rgba(245,166,166,0.15)",
                display: "flex", alignItems: "center", justifyContent: "center",
                margin: "0 auto 16px",
              }}>
                <Wifi size={28} style={{ color: "#F5A6A6" }} />
              </div>
              <div style={{ fontSize: "18px", fontWeight: 600, color: "#F5A6A6", marginBottom: "12px" }}>
                未检测到魔镜热点
              </div>
              <div style={{ fontSize: "14px", color: "#666666", lineHeight: "1.6" }}>
                请检查是否已连接到名为<span style={{ fontWeight: 600, color: "#D4B06A" }}>"魔镜"</span>的热点，<br />
                连接成功后再点击重新检查
              </div>
            </div>

            <button
              onClick={onRetry}
              style={{
                width: "100%",
                padding: "14px",
                backgroundColor: "#F3CFCB",
                color: "#2B2B2B",
                fontSize: "16px",
                fontWeight: 500,
                border: "2px solid rgba(212,176,106,0.3)",
                borderRadius: "8px",
                cursor: "pointer",
                boxShadow: "0 2px 8px rgba(212,176,106,0.25)",
                transition: "all 0.2s",
                marginBottom: "10px",
              }}
              onMouseDown={(e) => { e.currentTarget.style.transform = "scale(0.98)"; }}
              onMouseUp={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
              onMouseLeave={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
            >
              重新检查
            </button>

            <button
              onClick={onClose}
              style={{
                width: "100%",
                padding: "12px",
                backgroundColor: "#FFFFFF",
                color: "#999999",
                fontSize: "14px",
                fontWeight: 400,
                border: "1px solid #EEEEEE",
                borderRadius: "8px",
                cursor: "pointer",
                transition: "all 0.2s",
              }}
            >
              返回
            </button>
          </>
        )}
      </motion.div>
    </motion.div>
  );
}
