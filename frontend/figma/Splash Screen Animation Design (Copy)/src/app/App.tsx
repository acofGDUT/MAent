import { useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { IntroScreen } from "./components/IntroScreen";
import { TabBarApp } from "./components/TabBarApp";
import { FloatingMirror } from "./components/FloatingMirror";
import type { AgentId } from "./components/ChatPage";

export default function App() {
  const [entered, setEntered] = useState(false);
  const [showBubble, setShowBubble] = useState(false);
  const [requestedAgent, setRequestedAgent] = useState<AgentId | null>(null);

  return (
    <div className="fixed inset-0 overflow-auto no-scrollbar">
      <AnimatePresence mode="wait">
        {!entered ? (
          <motion.div key="intro" className="fixed inset-0">
            <IntroScreen onComplete={() => setEntered(true)} />
          </motion.div>
        ) : (
          <motion.div
            key="main"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ duration: 1.2, ease: "easeOut" }}
            className="min-h-full"
          >
            <TabBarApp
              onMainChatExit={() => setShowBubble(true)}
              requestedAgent={requestedAgent}
              onRequestedAgentHandled={() => setRequestedAgent(null)}
            />
          </motion.div>
        )}
      </AnimatePresence>

      {/* Global floating mirror bubble — persists across all views */}
      <FloatingMirror
        visible={showBubble}
        onOpenAgent={(id) => {
          setShowBubble(false); // briefly hide bubble while navigating
          setTimeout(() => {
            setRequestedAgent(id);
            setShowBubble(true);
          }, 50);
        }}
      />
    </div>
  );
}