import { useState, useEffect } from "react";
import { motion, AnimatePresence } from "motion/react";
import { Sparkles } from "lucide-react";

// ─── Burst Star ──────────────────────────────────────────────────────────────
interface BurstStar { id: number; angle: number; dist: number; size: number; delay: number; }
interface AmbientStar { id: number; x: number; y: number; size: number; delay: number; dur: number; drift: number; }

function seededRand(seed: number) {
  let s = seed;
  return () => { s = (s * 16807 + 0) % 2147483647; return (s - 1) / 2147483646; };
}

function makeBurst(n: number): BurstStar[] {
  const r = seededRand(42);
  return Array.from({ length: n }, (_, i) => ({
    id: i, angle: (i / n) * 360 + r() * 20,
    dist: 55 + r() * 90, size: 7 + r() * 7, delay: i * 0.04,
  }));
}
function makeAmbient(n: number): AmbientStar[] {
  const r = seededRand(77);
  return Array.from({ length: n }, (_, i) => ({
    id: i, x: 4 + r() * 92, y: 4 + r() * 88,
    size: 6 + r() * 7, delay: r() * 4, dur: 2.5 + r() * 2.5, drift: -6 + r() * 12,
  }));
}

const BURST_STARS = makeBurst(12);
const AMBIENT_STARS = makeAmbient(9);

// ─── Component ───────────────────────────────────────────────────────────────
export function MagicEntranceEffect({ triggered = true }: { triggered?: boolean }) {
  const [showBurst, setShowBurst] = useState(false);

  useEffect(() => {
    if (triggered) {
      setShowBurst(true);
      const t = setTimeout(() => setShowBurst(false), 2200);
      return () => clearTimeout(t);
    }
  }, [triggered]);

  return (
    <div style={{ position: "absolute", inset: 0, pointerEvents: "none", zIndex: 20, overflow: "hidden" }}>

      {/* ── Burst layer ── */}
      <AnimatePresence>
        {showBurst && (
          <motion.div
            key="burst-wrapper"
            initial={{ opacity: 1 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
            transition={{ duration: 0.5, delay: 1.6 }}
            style={{ position: "absolute", inset: 0, display: "flex", alignItems: "center", justifyContent: "center" }}
          >
            {/* Central glow pulse */}
            <motion.div
              initial={{ scale: 0, opacity: 0.9 }}
              animate={{ scale: 4, opacity: 0 }}
              transition={{ duration: 1.6, ease: "easeOut" }}
              style={{
                position: "absolute", width: 56, height: 56, borderRadius: "50%",
                background: "radial-gradient(circle, rgba(212,176,106,0.55) 0%, transparent 70%)",
              }}
            />
            {/* Radiating sparkle stars */}
            {BURST_STARS.map((s) => {
              const rad = (s.angle * Math.PI) / 180;
              return (
                <motion.div
                  key={s.id}
                  initial={{ x: 0, y: 0, opacity: 1, scale: 0.2, rotate: 0 }}
                  animate={{ x: Math.cos(rad) * s.dist, y: Math.sin(rad) * s.dist, opacity: 0, scale: 1.4, rotate: 90 }}
                  transition={{ duration: 1.3, delay: s.delay, ease: [0.2, 0, 0.3, 1] }}
                  style={{ position: "absolute" }}
                >
                  <Sparkles size={s.size} style={{ color: "#D4B06A" }} />
                </motion.div>
              );
            })}
            {/* Ring of small diamonds */}
            {Array.from({ length: 8 }, (_, i) => {
              const angle = (i / 8) * 360;
              const rad = (angle * Math.PI) / 180;
              return (
                <motion.div
                  key={`d${i}`}
                  initial={{ x: 0, y: 0, opacity: 0.9, scale: 0 }}
                  animate={{ x: Math.cos(rad) * 40, y: Math.sin(rad) * 40, opacity: 0, scale: 1 }}
                  transition={{ duration: 0.9, delay: 0.1 + i * 0.03, ease: "easeOut" }}
                  style={{
                    position: "absolute", width: 5, height: 5,
                    backgroundColor: "#D4B06A", borderRadius: 1, transform: "rotate(45deg)",
                  }}
                />
              );
            })}
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── Persistent ambient sparkles ── */}
      {AMBIENT_STARS.map((s) => (
        <motion.div
          key={s.id}
          style={{ position: "absolute", left: `${s.x}%`, top: `${s.y}%` }}
          animate={{ opacity: [0.1, 0.55, 0.1], scale: [0.8, 1.25, 0.8], y: [0, s.drift, 0] }}
          transition={{ duration: s.dur, delay: s.delay, repeat: Infinity, ease: "easeInOut" }}
        >
          <Sparkles size={s.size} style={{ color: "#D4B06A" }} />
        </motion.div>
      ))}
    </div>
  );
}

// ─── Decorative Border Ring (for dialogs/headers) ───────────────────────────
export function MagicBorderDots() {
  return (
    <>
      {/* Top horizontal line of small dots */}
      {[-32, -16, 0, 16, 32].map((offset, i) => (
        <motion.div
          key={`top-${i}`}
          style={{
            position: "absolute", top: -3, left: "50%",
            transform: `translateX(calc(-50% + ${offset}px)) rotate(45deg)`,
            width: 3, height: 3, backgroundColor: "rgba(212,176,106,0.5)",
            borderRadius: 0.5, pointerEvents: "none",
          }}
          animate={{ opacity: [0.3, 0.8, 0.3] }}
          transition={{ duration: 2 + i * 0.3, delay: i * 0.2, repeat: Infinity, ease: "easeInOut" }}
        />
      ))}
      {[-32, -16, 0, 16, 32].map((offset, i) => (
        <motion.div
          key={`bot-${i}`}
          style={{
            position: "absolute", bottom: -3, left: "50%",
            transform: `translateX(calc(-50% + ${offset}px)) rotate(45deg)`,
            width: 3, height: 3, backgroundColor: "rgba(212,176,106,0.5)",
            borderRadius: 0.5, pointerEvents: "none",
          }}
          animate={{ opacity: [0.3, 0.8, 0.3] }}
          transition={{ duration: 2 + i * 0.3, delay: 1 + i * 0.2, repeat: Infinity, ease: "easeInOut" }}
        />
      ))}
    </>
  );
}
