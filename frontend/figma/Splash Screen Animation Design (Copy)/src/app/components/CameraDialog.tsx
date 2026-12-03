import { motion } from "motion/react";
import { Camera, Loader2 } from "lucide-react";
import { useState } from "react";

interface CameraDialogProps {
  onAllow: () => void;
  onDeny: () => void;
}

export function CameraDialog({ onAllow, onDeny }: CameraDialogProps) {
  const [loading, setLoading] = useState(false);

  const handleAllow = async () => {
    setLoading(true);
    await new Promise((r) => setTimeout(r, 800));
    onAllow();
  };

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      style={{
        position: "fixed",
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        backgroundColor: "rgba(0,0,0,0.6)",
        backdropFilter: "blur(8px)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        zIndex: 9999,
      }}
      onClick={onDeny}
    >
      <motion.div
        initial={{ scale: 0.8, opacity: 0, y: 30 }}
        animate={{ scale: 1, opacity: 1, y: 0 }}
        exit={{ scale: 0.9, opacity: 0 }}
        transition={{ type: "spring", damping: 25, stiffness: 300 }}
        onClick={(e) => e.stopPropagation()}
        style={{
          position: "relative",
          width: "340px",
          maxWidth: "90vw",
        }}
      >
        {/* Camera body - rounded rectangle shape */}
        <div
          style={{
            backgroundColor: "#FFF6F4",
            borderRadius: "24px",
            padding: "32px 24px 24px",
            boxShadow: "0 8px 32px rgba(0,0,0,0.2), inset 0 0 0 2px rgba(212,176,106,0.3)",
            position: "relative",
          }}
        >
          {/* Camera lens decoration at top */}
          <div
            style={{
              position: "absolute",
              top: "-24px",
              left: "50%",
              transform: "translateX(-50%)",
              width: "56px",
              height: "56px",
              backgroundColor: "#FFF6F4",
              borderRadius: "50%",
              border: "3px solid rgba(212,176,106,0.4)",
              boxShadow: "0 4px 16px rgba(0,0,0,0.15), inset 0 0 0 8px rgba(243,207,203,0.5)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <div
              style={{
                width: "32px",
                height: "32px",
                backgroundColor: "rgba(212,176,106,0.2)",
                borderRadius: "50%",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <Camera size={20} style={{ color: "#D4B06A" }} />
            </div>
          </div>

          {/* Gold sparkles */}
          <GoldSparkles />

          {/* Title */}
          <div style={{ textAlign: "center", marginTop: "8px", marginBottom: "16px" }}>
            <div
              style={{
                fontSize: "20px",
                fontWeight: 600,
                color: "#2B2B2B",
                marginBottom: "4px",
                fontFamily: "'Noto Sans SC', sans-serif",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                gap: "6px",
              }}
            >
              <span style={{ color: "#D4B06A" }}>✨</span>
              相机唤醒中
              <span style={{ color: "#D4B06A" }}>✨</span>
            </div>
          </div>

          {/* Description */}
          <p
            style={{
              fontSize: "14px",
              lineHeight: "1.6",
              color: "#666666",
              textAlign: "center",
              marginBottom: "24px",
              whiteSpace: "pre-line",
            }}
          >
            魔镜需要使用你的相机权限，
            以提供拍摄和分析服务。
          </p>

          {/* Buttons */}
          <button
            onClick={handleAllow}
            disabled={loading}
            style={{
              width: "100%",
              height: "44px",
              backgroundColor: "#F3CFCB",
              color: "#2B2B2B",
              border: "none",
              borderRadius: "8px",
              fontSize: "16px",
              fontWeight: 500,
              cursor: loading ? "not-allowed" : "pointer",
              marginBottom: "12px",
              boxShadow: "inset 0 0 0 1px rgba(212,176,106,0.4), 0 2px 8px rgba(212,176,106,0.2)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              gap: "8px",
              opacity: loading ? 0.7 : 1,
            }}
          >
            {loading && <Loader2 size={18} style={{ animation: "spin 1s linear infinite" }} />}
            {loading ? "相机唤醒中..." : "同意唤醒"}
          </button>

          <button
            onClick={onDeny}
            style={{
              background: "none",
              border: "none",
              color: "#8A8A8A",
              fontSize: "14px",
              cursor: "pointer",
              padding: "8px",
              width: "100%",
            }}
          >
            先不开启
          </button>
        </div>
      </motion.div>

      <style>{`
        @keyframes spin {
          from { transform: rotate(0deg); }
          to { transform: rotate(360deg); }
        }
      `}</style>
    </motion.div>
  );
}

// Gold sparkles decoration component
function GoldSparkles() {
  const sparkles = [
    { top: "12%", left: "10%", size: 3, opacity: 0.6 },
    { top: "15%", right: "12%", size: 4, opacity: 0.8 },
    { top: "82%", left: "15%", size: 3.5, opacity: 0.7 },
    { top: "80%", right: "18%", size: 3, opacity: 0.6 },
  ];

  return (
    <>
      {sparkles.map((sparkle, i) => (
        <motion.div
          key={i}
          initial={{ opacity: 0, scale: 0 }}
          animate={{ opacity: sparkle.opacity, scale: 1 }}
          transition={{ delay: 0.2 + i * 0.1, duration: 0.4 }}
          style={{
            position: "absolute",
            top: sparkle.top,
            left: sparkle.left,
            right: sparkle.right,
            width: `${sparkle.size}px`,
            height: `${sparkle.size}px`,
            backgroundColor: "#D4B06A",
            borderRadius: "50%",
            boxShadow: "0 0 6px rgba(212,176,106,0.8)",
            pointerEvents: "none",
          }}
        />
      ))}
    </>
  );
}
