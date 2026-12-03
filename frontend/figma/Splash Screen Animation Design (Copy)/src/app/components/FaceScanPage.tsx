import { useState, useEffect } from "react";
import { X, Zap } from "lucide-react";
import { motion, AnimatePresence } from "motion/react";
import { ImageWithFallback } from "./figma/ImageWithFallback";

interface FaceScanPageProps {
  onClose: (captured?: boolean) => void;
}

export function FaceScanPage({ onClose }: FaceScanPageProps) {
  const [scanning, setScanning] = useState(false);

  useEffect(() => {
    const t = setTimeout(() => setScanning(true), 600);
    return () => clearTimeout(t);
  }, []);

  return (
    <div style={{
      position: "absolute", inset: 0, zIndex: 300,
      backgroundColor: "#000000", display: "flex", flexDirection: "column",
      overflow: "hidden",
    }}>
      {/* Camera preview background */}
      <div style={{
        position: "absolute", inset: 0,
        background: "linear-gradient(180deg, #1a1a2e 0%, #16213e 50%, #0f0f1a 100%)",
      }} />

      {/* Dark overlay with face cutout */}
      <div style={{
        position: "absolute", inset: 0,
        background: "radial-gradient(ellipse 58% 38% at 50% 42%, transparent 48%, rgba(0,0,0,0.72) 52%)",
        pointerEvents: "none",
      }} />

      {/* Face outline - dashed ellipse */}
      <svg
        style={{ position: "absolute", top: 0, left: 0, width: "100%", height: "100%", pointerEvents: "none" }}
        viewBox="0 0 375 812"
        preserveAspectRatio="xMidYMid meet"
        fill="none"
      >
        <ellipse
          cx="187.5" cy="340" rx="108" ry="152"
          stroke="rgba(255,255,255,0.5)"
          strokeWidth="2"
          strokeDasharray="8 6"
          fill="none"
        />
      </svg>

      {/* Scanning line animation */}
      <AnimatePresence>
        {scanning && (
          <motion.div
            initial={{ top: "25%" }}
            animate={{ top: ["25%", "55%", "25%"] }}
            transition={{ duration: 2.5, repeat: Infinity, ease: "easeInOut" }}
            style={{
              position: "absolute", left: "18%", right: "18%", height: 2,
              background: "linear-gradient(90deg, transparent, rgba(243,207,203,0.8), rgba(212,176,106,0.6), rgba(243,207,203,0.8), transparent)",
              boxShadow: "0 0 12px rgba(243,207,203,0.5)",
              pointerEvents: "none", zIndex: 10,
            }}
          />
        )}
      </AnimatePresence>

      {/* Close button */}
      <button
        onClick={onClose}
        style={{
          position: "absolute", top: 52, left: 20, zIndex: 20,
          width: 32, height: 32,
          background: "none", border: "none", cursor: "pointer",
          display: "flex", alignItems: "center", justifyContent: "center",
          padding: 0,
        }}
      >
        <X size={24} strokeWidth={2.5} style={{ color: "#FFFFFF" }} />
      </button>

      {/* Title area */}
      <div style={{
        position: "absolute", top: 0, left: 0, right: 0,
        display: "flex", flexDirection: "column", alignItems: "center",
        paddingTop: 100, zIndex: 10, pointerEvents: "none",
      }}>
        <p style={{
          fontSize: "18px", fontWeight: 500, color: "#FFFFFF",
          textAlign: "center", marginBottom: 8,
          textShadow: "0 1px 8px rgba(0,0,0,0.3)",
        }}>
          请保持正面人脸在识别圈中
        </p>
        <p style={{
          fontSize: "14px", fontWeight: 400, color: "rgba(255,255,255,0.64)",
          textAlign: "center",
          textShadow: "0 1px 6px rgba(0,0,0,0.2)",
        }}>
          露出全脸，保证光线充足柔和
        </p>
      </div>

      {/* Bottom controls */}
      <div style={{
        position: "absolute", bottom: 0, left: 0, right: 0,
        display: "flex", alignItems: "center", justifyContent: "center",
        paddingBottom: 56, zIndex: 20,
        gap: 48,
      }}>
        {/* Thumbnail */}
        <div style={{
          width: 48, height: 48, borderRadius: 8, overflow: "hidden",
          border: "3px solid #FFFFFF",
          boxShadow: "0 2px 8px rgba(0,0,0,0.3)",
          backgroundColor: "rgba(255,255,255,0.1)",
        }} />

        {/* Shutter button */}
        <motion.button
          whileTap={{ scale: 0.9 }}
          onClick={() => onClose(true)}
          style={{
            width: 72, height: 72, borderRadius: "50%",
            background: "#FFFFFF",
            border: "5px solid #FFFFFF",
            boxShadow: "inset 0 0 0 3px rgba(0,0,0,0.08), 0 2px 12px rgba(0,0,0,0.25)",
            cursor: "pointer", padding: 0,
            display: "flex", alignItems: "center", justifyContent: "center",
          }}
        >
          <div style={{
            width: 58, height: 58, borderRadius: "50%",
            backgroundColor: "#FFFFFF",
            border: "2px solid rgba(0,0,0,0.06)",
          }} />
        </motion.button>

        {/* Flash toggle */}
        <button style={{
          width: 48, height: 48, borderRadius: "50%",
          border: "3px solid #FFFFFF",
          backgroundColor: "transparent",
          cursor: "pointer", padding: 0,
          display: "flex", alignItems: "center", justifyContent: "center",
        }}>
          <Zap size={22} strokeWidth={2} style={{ color: "#FFFFFF" }} fill="#FFFFFF" />
        </button>
      </div>
    </div>
  );
}
