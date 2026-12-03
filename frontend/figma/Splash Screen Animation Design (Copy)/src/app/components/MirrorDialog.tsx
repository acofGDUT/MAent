import { motion } from "motion/react";
import { X } from "lucide-react";
import goldFrameImg from "figma:asset/89b5095a725003a3d097a4481237db50cb65405c.png";

interface MirrorDialogProps {
  children: React.ReactNode;
  onClose?: () => void;
  showClose?: boolean;
  width?: number;
  height?: number;
}

export function MirrorDialog({ children, onClose, showClose = false, width = 340, height = 400 }: MirrorDialogProps) {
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
        padding: "20px",
      }}
      onClick={onClose}
    >
      <motion.div
        initial={{ scale: 0.8, opacity: 0, y: 30 }}
        animate={{ scale: 1, opacity: 1, y: 0 }}
        exit={{ scale: 0.9, opacity: 0 }}
        transition={{ type: "spring", damping: 25, stiffness: 300 }}
        onClick={(e) => e.stopPropagation()}
        style={{
          position: "relative",
          width: `${width}px`,
          maxWidth: "90vw",
          minHeight: `${height}px`,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        {/* Gold ornate frame as background */}
        <div
          style={{
            position: "absolute",
            top: "50%",
            left: "50%",
            transform: "translate(-50%, -50%)",
            width: "100%",
            height: "auto",
            aspectRatio: "1 / 1.4",
            backgroundImage: `url(${goldFrameImg})`,
            backgroundSize: "contain",
            backgroundPosition: "center",
            backgroundRepeat: "no-repeat",
            pointerEvents: "none",
            zIndex: 2,
          }}
        />

        {/* Content container with mirror gradient background */}
        <div
          style={{
            position: "relative",
            width: "68%",
            maxWidth: "280px",
            minHeight: "300px",
            backgroundColor: "#FFF6F4",
            borderRadius: "50% 50% 50% 50% / 60% 60% 40% 40%",
            padding: "40px 24px 32px",
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            justifyContent: "flex-start",
            zIndex: 1,
            boxShadow: "inset 0 2px 8px rgba(0,0,0,0.05)",
          }}
        >
          {/* Gold sparkles decoration */}
          <GoldSparkles />

          {showClose && onClose && (
            <button
              onClick={onClose}
              style={{
                position: "absolute",
                top: "12px",
                right: "12px",
                background: "rgba(255,255,255,0.9)",
                border: "1px solid rgba(212,176,106,0.3)",
                borderRadius: "50%",
                width: "28px",
                height: "28px",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                cursor: "pointer",
                zIndex: 10,
              }}
            >
              <X size={16} style={{ color: "#8B6914" }} />
            </button>
          )}

          {children}
        </div>
      </motion.div>
    </motion.div>
  );
}

// Gold sparkles decoration component
function GoldSparkles() {
  const sparkles = [
    { top: "8%", left: "15%", size: 3, opacity: 0.6 },
    { top: "12%", right: "20%", size: 4, opacity: 0.8 },
    { top: "88%", left: "18%", size: 3.5, opacity: 0.7 },
    { top: "85%", right: "22%", size: 3, opacity: 0.6 },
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
