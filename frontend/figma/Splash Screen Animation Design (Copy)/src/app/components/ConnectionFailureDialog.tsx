import { MirrorDialog } from "./MirrorDialog";
import { AlertTriangle, Wifi } from "lucide-react";
import { motion } from "motion/react";

interface ConnectionFailureDialogProps {
  onRetry: () => void;
  onClose: () => void;
}

export function ConnectionFailureDialog({ onRetry, onClose }: ConnectionFailureDialogProps) {
  return (
    <MirrorDialog onClose={onClose} width={360} height={440}>
      <div
        style={{
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          width: "100%",
          paddingTop: "8px",
        }}
      >
        {/* Error Icon */}
        <motion.div
          initial={{ scale: 0, rotate: -180 }}
          animate={{ scale: 1, rotate: 0 }}
          transition={{ delay: 0.2, type: "spring", stiffness: 200, damping: 15 }}
          style={{
            width: "64px",
            height: "64px",
            borderRadius: "50%",
            backgroundColor: "rgba(245,166,166,0.15)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            marginBottom: "20px",
          }}
        >
          <AlertTriangle size={32} style={{ color: "#F5A6A6" }} />
        </motion.div>

        {/* Title */}
        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            gap: "6px",
            marginBottom: "12px",
          }}
        >
          <span style={{ fontSize: "18px", color: "#D4B06A" }}>✨</span>
          <h3
            style={{
              fontSize: "20px",
              fontWeight: 600,
              color: "#2B2B2B",
              fontFamily: "'Noto Serif SC', serif",
              letterSpacing: "0.05em",
            }}
          >
            魔镜绑定失败
          </h3>
          <span style={{ fontSize: "18px", color: "#D4B06A" }}>✨</span>
        </div>

        {/* Error Message */}
        <motion.div
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3 }}
          style={{
            marginBottom: "24px",
            textAlign: "center",
          }}
        >
          <p
            style={{
              fontSize: "14px",
              lineHeight: "1.7",
              color: "#666666",
              marginBottom: "8px",
              fontFamily: "'Noto Sans SC', sans-serif",
            }}
          >
            打开手机【设置】→ WiFi，点击连接魔镜热点
          </p>
          <div
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: "8px",
              padding: "8px 16px",
              backgroundColor: "rgba(212,176,106,0.1)",
              borderRadius: "8px",
              marginTop: "8px",
            }}
          >
            <Wifi size={16} style={{ color: "#D4B06A" }} />
            <span
              style={{
                fontSize: "14px",
                fontWeight: 500,
                color: "#6B4F3F",
                fontFamily: "'Roboto', sans-serif",
              }}
            >
              魔镜
            </span>
          </div>
        </motion.div>

        {/* Error Detail */}
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.4 }}
          style={{
            width: "100%",
            padding: "12px 16px",
            backgroundColor: "rgba(245,166,166,0.08)",
            borderRadius: "8px",
            border: "1px solid rgba(245,166,166,0.15)",
            marginBottom: "24px",
          }}
        >
          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: "8px",
              marginBottom: "4px",
            }}
          >
            <div
              style={{
                width: "20px",
                height: "20px",
                borderRadius: "50%",
                backgroundColor: "rgba(245,166,166,0.2)",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <span style={{ fontSize: "12px" }}>⚠️</span>
            </div>
            <span
              style={{
                fontSize: "13px",
                fontWeight: 600,
                color: "#F5A6A6",
              }}
            >
              魔镜绑定失败，请重试
            </span>
          </div>
        </motion.div>

        {/* Retry Button */}
        <motion.button
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.5 }}
          whileTap={{ scale: 0.95 }}
          onClick={onRetry}
          style={{
            width: "100%",
            height: "44px",
            backgroundColor: "#F3CFCB",
            color: "#2B2B2B",
            border: "none",
            borderRadius: "8px",
            fontSize: "16px",
            fontWeight: 500,
            cursor: "pointer",
            boxShadow: "inset 0 0 0 1px rgba(212,176,106,0.4), 0 2px 8px rgba(212,176,106,0.2)",
            fontFamily: "'Noto Sans SC', sans-serif",
          }}
        >
          魔镜契约已立，继续前行
        </motion.button>
      </div>
    </MirrorDialog>
  );
}
