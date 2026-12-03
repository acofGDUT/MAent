import { useState } from "react";
import { motion, AnimatePresence } from "motion/react";
import {
  ScanFace,
  FlaskConical,
  Package,
  CalendarDays,
  BookOpen,
  NotebookPen,
  Lightbulb,
  Camera,
  Microscope,
  ShoppingBag,
  BarChart2,
  History,
  FileText,
  Settings,
  Star,
  Droplets,
  X,
  ChevronRight,
} from "lucide-react";

// ─── Feature catalog ─────────────────────────────────────────────────────────
export interface Feature {
  id: string;
  label: string;
  Icon: React.FC<{ size?: number; strokeWidth?: number; style?: React.CSSProperties }>;
  color: string;
  bg: string;
  category: string;
}

export const ALL_FEATURES: Feature[] = [
  // 分析工具
  { id: "skin-analysis",  label: "肤质分析",  Icon: ScanFace,     color: "#F2C4B3", bg: "rgba(242,196,179,0.15)", category: "分析工具" },
  { id: "ingredient",     label: "成分检测",  Icon: FlaskConical, color: "#7BB8D4", bg: "rgba(123,184,212,0.15)", category: "分析工具" },
  { id: "photo-scan",     label: "拍照识别",  Icon: Camera,       color: "#C4B3F2", bg: "rgba(196,179,242,0.15)", category: "分析工具" },
  { id: "pore-detect",    label: "毛孔侦测",  Icon: Microscope,   color: "#B8A4E0", bg: "rgba(184,164,224,0.15)", category: "分析工具" },
  // 护肤工具
  { id: "advisor",        label: "护肤建议",  Icon: Lightbulb,    color: "#90C4A9", bg: "rgba(144,196,169,0.15)", category: "护肤工具" },
  { id: "calendar",       label: "护肤日历",  Icon: CalendarDays, color: "#E8B86D", bg: "rgba(232,184,109,0.15)", category: "护肤工具" },
  { id: "hydration",      label: "水分监测",  Icon: Droplets,     color: "#6DBAE8", bg: "rgba(109,186,232,0.15)", category: "护肤工具" },
  { id: "recommend",      label: "产品推荐",  Icon: Star,         color: "#F2D06E", bg: "rgba(242,208,110,0.15)", category: "护肤工具" },
  // 记录管理
  { id: "diary",          label: "肌肤日记",  Icon: NotebookPen,  color: "#F2A6A6", bg: "rgba(242,166,166,0.15)", category: "记录管理" },
  { id: "cabinet",        label: "护肤柜",    Icon: Package,      color: "#A6C4F2", bg: "rgba(166,196,242,0.15)", category: "记录管理" },
  { id: "history",        label: "使用记录",  Icon: History,      color: "#C4D9A6", bg: "rgba(196,217,166,0.15)", category: "记录管理" },
  { id: "report",         label: "数据报告",  Icon: BarChart2,    color: "#F2C4B3", bg: "rgba(242,196,179,0.15)", category: "记录管理" },
  // 知识库
  { id: "wiki",           label: "护肤百科",  Icon: BookOpen,     color: "#90C4A9", bg: "rgba(144,196,169,0.15)", category: "知识库" },
  { id: "shopping",       label: "品牌指南",  Icon: ShoppingBag,  color: "#E8B86D", bg: "rgba(232,184,109,0.15)", category: "知识库" },
  { id: "article",        label: "护肤文章",  Icon: FileText,     color: "#7BB8D4", bg: "rgba(123,184,212,0.15)", category: "知识库" },
  { id: "settings",       label: "设置",      Icon: Settings,     color: "#BBBBBB", bg: "rgba(187,187,187,0.15)", category: "知识库" },
];

const CATEGORIES = ["分析工具", "护肤工具", "记录管理", "知识库"];

// ─── Feature Icon Bubble ─────────────────────────────────────────────────────
export function FeatureIcon({ feature, size = 44 }: { feature: Feature; size?: number }) {
  return (
    <div style={{
      width: size, height: size, borderRadius: size * 0.35,
      backgroundColor: feature.bg,
      display: "flex", alignItems: "center", justifyContent: "center",
    }}>
      <feature.Icon size={size * 0.45} strokeWidth={1.8} style={{ color: feature.color }} />
    </div>
  );
}

// ─── Feature Drawer ───────────────────────────────────────────────────────────
function FeatureDrawer({
  onClose,
  onSelect,
}: {
  onClose: () => void;
  onSelect: (f: Feature) => void;
}) {
  const [activeCategory, setActiveCategory] = useState<string | null>(null);
  const filtered = activeCategory
    ? ALL_FEATURES.filter((f) => f.category === activeCategory)
    : ALL_FEATURES;

  return (
    <>
      <motion.div
        initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
        onClick={onClose}
        style={{ position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.3)", zIndex: 200 }}
      />
      <motion.div
        initial={{ y: "100%" }} animate={{ y: 0 }} exit={{ y: "100%" }}
        transition={{ type: "spring", damping: 28, stiffness: 300 }}
        style={{
          position: "fixed", bottom: 0, left: 0, right: 0,
          height: "72vh", backgroundColor: "#FFFFFF",
          borderRadius: "22px 22px 0 0", zIndex: 201,
          display: "flex", flexDirection: "column", overflow: "hidden",
          boxShadow: "0 -8px 40px rgba(0,0,0,0.12)",
        }}
      >
        {/* Handle */}
        <div style={{ padding: "12px 0 0", flexShrink: 0 }}>
          <div style={{ width: 36, height: 4, borderRadius: 2, backgroundColor: "#DDDDDD", margin: "0 auto" }} />
        </div>

        {/* Header */}
        <div style={{
          padding: "10px 18px 8px", display: "flex",
          alignItems: "center", justifyContent: "space-between", flexShrink: 0,
        }}>
          <span style={{ fontSize: "16px", fontWeight: 600, color: "#333333" }}>功能中心</span>
          <button onClick={onClose} style={{
            width: 28, height: 28, borderRadius: "50%", backgroundColor: "#F5F5F5",
            border: "none", cursor: "pointer", display: "flex", alignItems: "center",
            justifyContent: "center", color: "#888888",
          }}>
            <X size={15} />
          </button>
        </div>

        {/* Category filter pills */}
        <div style={{
          display: "flex", gap: "8px", padding: "4px 16px 10px",
          overflowX: "auto", flexShrink: 0,
        }} className="no-scrollbar">
          <button
            onClick={() => setActiveCategory(null)}
            style={{
              flexShrink: 0, height: "28px", padding: "0 12px",
              borderRadius: "999px", border: "none", cursor: "pointer", fontSize: "12px", fontWeight: 500,
              background: activeCategory === null ? "#F3CFCB" : "#F0F0F0",
              color: activeCategory === null ? "#2B2B2B" : "#666666",
              transition: "all 0.18s",
              boxShadow: activeCategory === null ? "0 0 8px rgba(212,176,106,0.25), inset 0 0 0 1px rgba(212,176,106,0.5)" : "none",
            }}
          >全部</button>
          {CATEGORIES.map((cat) => (
            <button
              key={cat}
              onClick={() => setActiveCategory(activeCategory === cat ? null : cat)}
              style={{
                flexShrink: 0, height: "28px", padding: "0 12px",
                borderRadius: "999px", border: "none", cursor: "pointer", fontSize: "12px", fontWeight: 500,
                backgroundColor: activeCategory === cat ? "#333333" : "#F0F0F0",
                color: activeCategory === cat ? "#FFFFFF" : "#666666",
                transition: "all 0.18s",
              }}
            >{cat}</button>
          ))}
        </div>

        {/* Feature grid */}
        <div className="no-scrollbar" style={{ flex: 1, overflowY: "auto", padding: "0 16px 24px" }}>
          {(activeCategory ? [activeCategory] : CATEGORIES).map((cat) => {
            const items = filtered.filter((f) => f.category === cat);
            if (!items.length) return null;
            return (
              <div key={cat} style={{ marginBottom: "20px" }}>
                {!activeCategory && (
                  <div style={{
                    display: "flex", alignItems: "center", justifyContent: "space-between",
                    marginBottom: "10px",
                  }}>
                    <span style={{ fontSize: "13px", fontWeight: 600, color: "#999999" }}>{cat}</span>
                    <span style={{ fontSize: "11px", color: "#CCCCCC" }}>
                      {items.length} 项
                    </span>
                  </div>
                )}
                <div style={{
                  display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: "12px 8px",
                }}>
                  {items.map((f) => (
                    <motion.button
                      key={f.id}
                      whileTap={{ scale: 0.93 }}
                      onClick={() => { onSelect(f); onClose(); }}
                      style={{
                        display: "flex", flexDirection: "column", alignItems: "center",
                        gap: "6px", background: "none", border: "none", cursor: "pointer",
                        padding: "4px 0",
                      }}
                    >
                      <FeatureIcon feature={f} size={52} />
                      <span style={{ fontSize: "11px", color: "#555555", textAlign: "center", lineHeight: 1.3 }}>
                        {f.label}
                      </span>
                    </motion.button>
                  ))}
                </div>
              </div>
            );
          })}
        </div>
      </motion.div>
    </>
  );
}

// ─── Capsule Nav ─────────────────────────────────────────────────────────────
export type NavShortcut = { feature: Feature; onTap: () => void };

interface CapsuleNavProps {
  shortcuts: Feature[];   // up to 3 recent
  activeFeatureId?: string;
  onShortcutTap: (f: Feature) => void;
  onMoreTap?: () => void; // called when a feature is selected from drawer
}

export function CapsuleNav({
  shortcuts,
  activeFeatureId,
  onShortcutTap,
  onMoreTap,
}: CapsuleNavProps) {
  const [drawerOpen, setDrawerOpen] = useState(false);

  const handleSelect = (f: Feature) => {
    onShortcutTap(f);
    onMoreTap?.();
  };

  return (
    <>
      <div style={{
        backgroundColor: "#1F1F1F",
        borderRadius: "999px",
        padding: "5px 7px",
        display: "flex", alignItems: "center", gap: "2px",
        boxShadow: "0 12px 40px rgba(0,0,0,0.25), 0 4px 12px rgba(0,0,0,0.12)",
      }}>
        {/* Shortcut slots (up to 3) */}
        {shortcuts.slice(0, 3).map((f) => {
          const isActive = activeFeatureId === f.id;
          return (
            <motion.button
              key={f.id}
              layout
              whileTap={{ scale: 0.92 }}
              onClick={() => onShortcutTap(f)}
              style={{
                width: 40, height: 40, borderRadius: "999px",
                backgroundColor: isActive ? f.bg : "transparent",
                display: "flex", alignItems: "center", justifyContent: "center",
                border: isActive ? `1.5px solid ${f.color}40` : "none",
                cursor: "pointer", transition: "background-color 0.18s",
                position: "relative",
              }}
            >
              <f.Icon size={20} strokeWidth={1.8} style={{ color: isActive ? f.color : "#888888" }} />
            </motion.button>
          );
        })}

        {/* Divider */}
        <div style={{ width: 1, height: 22, backgroundColor: "rgba(255,255,255,0.12)", margin: "0 3px" }} />

        {/* More button */}
        <motion.button
          whileTap={{ scale: 0.92 }}
          onClick={() => setDrawerOpen(true)}
          style={{
            width: 40, height: 40, borderRadius: "999px",
            backgroundColor: drawerOpen ? "rgba(255,255,255,0.12)" : "transparent",
            display: "flex", alignItems: "center", justifyContent: "center",
            border: "none", cursor: "pointer",
            flexDirection: "column", gap: "3px",
          }}
        >
          {/* 3×3 dot grid icon */}
          <svg width="18" height="18" viewBox="0 0 18 18" fill="none">
            {[0, 6, 12].map((cy) =>
              [0, 6, 12].map((cx) => (
                <circle key={`${cx}-${cy}`} cx={cx + 3} cy={cy + 3} r="1.6" fill={drawerOpen ? "#F2C4B3" : "#888888"} />
              ))
            )}
          </svg>
        </motion.button>
      </div>

      <AnimatePresence>
        {drawerOpen && (
          <FeatureDrawer
            onClose={() => setDrawerOpen(false)}
            onSelect={handleSelect}
          />
        )}
      </AnimatePresence>
    </>
  );
}