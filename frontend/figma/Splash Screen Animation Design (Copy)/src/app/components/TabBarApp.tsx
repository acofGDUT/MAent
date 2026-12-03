import { useState } from "react";
import { motion, AnimatePresence } from "motion/react";
import { MessageCircle, BookOpen, User } from "lucide-react";
import { MainPage } from "./MainPage";
import { SkinDiaryPage } from "./SkinDiaryPage";
import { ProfilePage } from "./ProfilePage";
import type { AgentId } from "./ChatPage";

type TabId = "chat" | "diary" | "profile";

interface TabBarAppProps {
  onMainChatExit?: () => void;
  requestedAgent?: AgentId | null;
  onRequestedAgentHandled?: () => void;
}

export function TabBarApp({ onMainChatExit, requestedAgent, onRequestedAgentHandled }: TabBarAppProps) {
  const [activeTab, setActiveTab] = useState<TabId>("chat");
  const [isInSubPage, setIsInSubPage] = useState(false);

  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#FFF6F4" }}>
      {/* Content Area */}
      <div className="flex-1 overflow-hidden">
        {activeTab === "chat" && (
          <MainPage
            onMainChatExit={onMainChatExit}
            requestedAgent={requestedAgent}
            onRequestedAgentHandled={onRequestedAgentHandled}
            onNavigateAway={() => setIsInSubPage(true)}
            onNavigateHome={() => setIsInSubPage(false)}
            onSwitchTab={(tab: TabId) => setActiveTab(tab)}
          />
        )}
        {activeTab === "diary" && <SkinDiaryPage onBack={() => setActiveTab("chat")} />}
        {activeTab === "profile" && (
          <ProfilePage
            onNavigateAway={() => {}}
            onNavigateHome={() => {}}
          />
        )}
      </div>

      {/* Global Dock Tab Bar */}
      <AnimatePresence>
        {!isInSubPage && (
          <DockTabBar activeTab={activeTab} onTabChange={setActiveTab} />
        )}
      </AnimatePresence>
    </div>
  );
}

// ─── Dock-style Tab Bar ────────────────────────────────────────────────────────
const GOLD_ACTIVE = "#8B6914";   // darker gold for active state

function DockTabBar({ activeTab, onTabChange }: { activeTab: TabId; onTabChange: (tab: TabId) => void }) {
  const tabs: { id: TabId; label: string; Icon: React.FC<{ size?: number; strokeWidth?: number; style?: React.CSSProperties }> }[] = [
    { id: "chat",    label: "对话",     Icon: MessageCircle },
    { id: "diary",   label: "肌肤日记", Icon: BookOpen },
    { id: "profile", label: "精灵服务", Icon: User },
  ];

  return (
    <motion.div
      initial={{ y: 72, opacity: 0 }}
      animate={{ y: 0, opacity: 1 }}
      exit={{ y: 72, opacity: 0 }}
      transition={{ duration: 0.3, ease: [0.4, 0, 0.2, 1] }}
      style={{
        position: "fixed",
        bottom: 20,
        left: 0, right: 0,
        marginLeft: "auto", marginRight: "auto",
        width: "fit-content",
        zIndex: 100,
        display: "flex",
        alignItems: "center",
        gap: "2px",
        // ← Lighter cream-pink, less saturated
        backgroundColor: "rgba(255,248,245,0.93)",
        backdropFilter: "blur(24px)",
        WebkitBackdropFilter: "blur(24px)",
        borderRadius: "32px",
        padding: "5px 6px",
        boxShadow:
          "0 4px 24px rgba(160,100,80,0.1), 0 1px 3px rgba(0,0,0,0.05), inset 0 1px 0 rgba(255,255,255,0.7)",
        border: "1px solid rgba(212,176,106,0.2)",
      }}
    >
      {tabs.map((tab) => {
        const isActive = tab.id === activeTab;
        return (
          <TabButton
            key={tab.id}
            id={tab.id}
            label={tab.label}
            Icon={tab.Icon}
            isActive={isActive}
            onTap={() => onTabChange(tab.id)}
          />
        );
      })}
    </motion.div>
  );
}

// ─── Individual tab button with expanding text ────────────────────────────────
function TabButton({
  label, Icon, isActive, onTap,
}: {
  id: TabId;
  label: string;
  Icon: React.FC<{ size?: number; strokeWidth?: number; style?: React.CSSProperties }>;
  isActive: boolean;
  onTap: () => void;
}) {
  return (
    <motion.button
      onClick={onTap}
      whileTap={{ scale: 0.88 }}
      layout
      transition={{ layout: { type: "spring", stiffness: 420, damping: 32 } }}
      style={{
        display: "flex",
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "center",
        gap: isActive ? 5 : 0,
        // When active: wider pill with white bg
        padding: isActive ? "7px 14px 7px 12px" : "7px 12px",
        borderRadius: "24px",
        backgroundColor: isActive ? "rgba(255,255,255,0.75)" : "transparent",
        border: "none",
        cursor: "pointer",
        overflow: "hidden",
        boxShadow: isActive
          ? "0 1px 6px rgba(139,105,20,0.12), inset 0 0 0 1px rgba(212,176,106,0.18)"
          : "none",
        flexShrink: 0,
      }}
    >
      {/* Icon — golden when active, dark when inactive */}
      <Icon
        size={20}
        strokeWidth={isActive ? 2.2 : 1.8}
        style={{
          color: isActive ? GOLD_ACTIVE : "#2B2B2B",
          flexShrink: 0,
          transition: "color 0.2s",
        }}
      />

      {/* Label — only rendered when active, animates in */}
      <AnimatePresence>
        {isActive && (
          <motion.span
            initial={{ opacity: 0, maxWidth: 0, marginLeft: 0 }}
            animate={{ opacity: 1, maxWidth: 80, marginLeft: 0 }}
            exit={{ opacity: 0, maxWidth: 0 }}
            transition={{ duration: 0.22, ease: "easeOut" }}
            style={{
              fontSize: "12px",
              fontWeight: 600,
              color: GOLD_ACTIVE,
              whiteSpace: "nowrap",
              overflow: "hidden",
              fontFamily: "'Noto Sans SC', sans-serif",
              letterSpacing: "0.01em",
              display: "block",
            }}
          >
            {label}
          </motion.span>
        )}
      </AnimatePresence>
    </motion.button>
  );
}