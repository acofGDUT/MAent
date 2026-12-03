import { useState, useMemo, useEffect } from "react";
import { motion, AnimatePresence } from "motion/react";
import { MagicEntranceEffect } from "./MagicEntranceEffect";
import { ConnectionFailureDialog } from "./ConnectionFailureDialog";
import {
  MessageCircle,
  Smartphone,
  X,
  ArrowLeft,
  CheckCircle2,
  XCircle,
  Loader2,
  Wifi,
  Camera,
  Image as ImageIcon,
  Sparkles,
  Flashlight,
  ImagePlus,
  ChevronDown,
  ChevronRight,
  Eye,
  EyeOff,
} from "lucide-react";
import svgPaths from "../../imports/svg-81aosl60aw";

interface IntroScreenProps {
  onComplete: () => void;
}

// ── Types ──
type ScreenStep =
  | "intro"
  | "register-phone"
  | "register-wechat"
  | "qrcode-bind"
  | "user-agreement"
  | "privacy-policy"
  | "hotspot-connect"
  | "hotspot-check"
  | "connecting-mirror"
  | "wifi-config"
  | "bind-success"
  | "bind-fail-already"
  | "bind-fail-offline"
  | "bind-fail-network"
  | "animating";

// ── Particle ──
function FloatingParticle({ x, y, delay, size, duration }: { x: number; y: number; delay: number; size: number; duration: number }) {
  return (
    <motion.div
      className="absolute rounded-full pointer-events-none"
      style={{ left: `${x}%`, top: `${y}%`, width: size, height: size, background: "white", boxShadow: "0 0 8px rgba(255,255,255,0.8)" }}
      animate={{ y: [-10, -40, -10], opacity: [0, 0.8, 0], scale: [0.5, 1.5, 0.5] }}
      transition={{ duration, delay, repeat: Infinity, ease: "easeInOut" }}
    />
  );
}

// ── Corner Line Decorations (elegant golden corner brackets like reference) ──
function CornerLineDecor({ inset = 10, size = 28, color = "rgba(212,176,106,0.45)", thickness = 1.5 }: { inset?: number; size?: number; color?: string; thickness?: number }) {
  const s = { position: "absolute" as const, pointerEvents: "none" as const, zIndex: 10 };
  return (
    <>
      {/* Top-left */}
      <div style={{ ...s, top: inset, left: inset, width: size, height: size, borderTop: `${thickness}px solid ${color}`, borderLeft: `${thickness}px solid ${color}` }} />
      {/* Top-right */}
      <div style={{ ...s, top: inset, right: inset, width: size, height: size, borderTop: `${thickness}px solid ${color}`, borderRight: `${thickness}px solid ${color}` }} />
      {/* Bottom-left */}
      <div style={{ ...s, bottom: inset, left: inset, width: size, height: size, borderBottom: `${thickness}px solid ${color}`, borderLeft: `${thickness}px solid ${color}` }} />
      {/* Bottom-right */}
      <div style={{ ...s, bottom: inset, right: inset, width: size, height: size, borderBottom: `${thickness}px solid ${color}`, borderRight: `${thickness}px solid ${color}` }} />
      {/* Small diamond at top center */}
      <div style={{ ...s, top: inset - 3, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: color }} />
      {/* Small diamond at bottom center */}
      <div style={{ ...s, bottom: inset - 3, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: color }} />
    </>
  );
}

// ── Gold Sparkle Stars ──
function GoldSparkles() {
  return (
    <>
      <motion.div
        style={{ position: "absolute", top: 14, left: 16, zIndex: 11 }}
        animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.85, 1.15, 0.85] }}
        transition={{ duration: 3, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={11} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div
        style={{ position: "absolute", top: 18, right: 20, zIndex: 11 }}
        animate={{ opacity: [0.2, 0.65, 0.2], scale: [0.9, 1.1, 0.9] }}
        transition={{ duration: 3.5, delay: 0.8, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={9} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div
        style={{ position: "absolute", bottom: 16, right: 18, zIndex: 11 }}
        animate={{ opacity: [0.25, 0.7, 0.25], scale: [0.8, 1.12, 0.8] }}
        transition={{ duration: 4, delay: 1.5, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={10} style={{ color: "#D4B06A" }} />
      </motion.div>
    </>
  );
}

// ── Confirm Dialog ──
function ConfirmDialog({ title, message, confirmText = "同意", cancelText = "拒绝", onConfirm, onCancel, icon }: {
  title: string; message: string; confirmText?: string; cancelText?: string;
  onConfirm: () => void; onCancel: () => void; icon?: React.ReactNode;
}) {
  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      className="fixed inset-0 flex items-center justify-center z-[200]"
      style={{ backgroundColor: "rgba(0,0,0,0.4)" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.9, opacity: 0 }}
        className="mx-6 w-full max-w-sm"
        style={{ backgroundColor: "#FFF6F4", borderRadius: "24px", padding: "32px 24px 24px", boxShadow: "0 20px 60px rgba(0,0,0,0.18)", position: "relative", overflow: "hidden", border: "1px solid rgba(212,176,106,0.2)" }}
      >
        <CornerLineDecor />
        <GoldSparkles />
        {icon && <div className="flex justify-center mb-4" style={{ position: "relative", zIndex: 12 }}>{icon}</div>}
        <h3 style={{ fontSize: "17px", fontWeight: 600, color: "#2B2B2B", textAlign: "center", marginBottom: "10px", position: "relative", zIndex: 12, fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.04em" }}>{title}</h3>
        <p style={{ fontSize: "14px", color: "#4F4F4F", textAlign: "center", lineHeight: 1.75, marginBottom: "24px", position: "relative", zIndex: 12, fontFamily: "'Noto Sans SC', sans-serif" }}>{message}</p>
        <div className="flex gap-3" style={{ position: "relative", zIndex: 12 }}>
          <motion.button
            whileTap={{ scale: 0.95 }}
            onClick={onCancel}
            className="flex-1"
            style={{
              height: "44px", borderRadius: "8px", backgroundColor: "#FFFFFF",
              border: "1px solid #F3CFCB", color: "#2B2B2B", fontSize: "15px", fontWeight: 500, cursor: "pointer",
              fontFamily: "'Noto Sans SC', sans-serif",
            }}
          >{cancelText}</motion.button>
          <motion.button
            whileTap={{ scale: 0.95 }}
            onClick={onConfirm}
            className="flex-1"
            style={{
              height: "44px", borderRadius: "8px", background: "#F3CFCB",
              border: "1px solid rgba(212,176,106,0.45)", color: "#2B2B2B", fontSize: "15px", fontWeight: 500, cursor: "pointer",
              boxShadow: "0 0 12px rgba(212,176,106,0.25)",
              fontFamily: "'Noto Sans SC', sans-serif",
            }}
          >{confirmText}</motion.button>
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── Status Dialog — vertical layout (icon above text) ──
function StatusDialog({ icon, message, subMessage, buttonText, onButton, onClose, celebrate }: {
  icon: React.ReactNode; message: string; subMessage?: string; buttonText?: string;
  onButton?: () => void; onClose?: () => void; celebrate?: boolean;
}) {
  const hasButton = !!buttonText && !!onButton;
  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      className="fixed inset-0 flex items-center justify-center z-[200]"
      style={{ backgroundColor: "rgba(0,0,0,0.38)" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0, y: 16 }} animate={{ scale: 1, opacity: 1, y: 0 }} exit={{ scale: 0.9, opacity: 0, y: 16 }}
        transition={{ duration: 0.28, ease: [0.25, 0.8, 0.25, 1] }}
        className="mx-6 w-full max-w-xs"
        style={{
          backgroundColor: "#FFF6F4", borderRadius: "24px",
          padding: hasButton ? "28px 24px 24px" : "24px",
          boxShadow: "0 20px 60px rgba(0,0,0,0.18)", position: "relative", overflow: "hidden",
          border: "1px solid rgba(212,176,106,0.25)",
        }}
      >
        <CornerLineDecor />
        <GoldSparkles />
        {celebrate && <MagicEntranceEffect triggered={true} />}
        {onClose && (
          <button onClick={onClose} style={{ position: "absolute", top: "14px", right: "14px", background: "none", border: "none", cursor: "pointer", color: "#8A8A8A", zIndex: 12 }}>
            <X size={18} />
          </button>
        )}
        {/* Vertical layout: icon above, text centered below */}
        <div style={{ position: "relative", zIndex: 12, display: "flex", flexDirection: "column", alignItems: "center", textAlign: "center", gap: "12px", marginBottom: hasButton ? "20px" : "0" }}>
          <div>{icon}</div>
          <div>
            <p style={{ fontSize: "15px", color: "#2B2B2B", fontWeight: 600, lineHeight: 1.6, fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.03em" }}>{message}</p>
            {subMessage && <p style={{ fontSize: "13px", color: "#8A8A8A", lineHeight: 1.65, marginTop: "6px", fontFamily: "'Noto Sans SC', sans-serif" }}>{subMessage}</p>}
          </div>
        </div>
        {hasButton && (
          <motion.button
            whileTap={{ scale: 0.95 }}
            onClick={onButton}
            style={{
              position: "relative", zIndex: 12, width: "100%",
              height: "44px", borderRadius: "8px", background: "#F3CFCB",
              border: "1px solid rgba(212,176,106,0.45)", color: "#2B2B2B", fontSize: "15px", fontWeight: 500, cursor: "pointer",
              boxShadow: "0 0 12px rgba(212,176,106,0.22)",
              fontFamily: "'Noto Sans SC', sans-serif",
            }}
          >{buttonText}</motion.button>
        )}
      </motion.div>
    </motion.div>
  );
}

// ── Full Page (Agreement / Privacy) ──
function LegalPage({ title, content, onBack }: { title: string; content: string; onBack: () => void }) {
  return (
    <motion.div
      initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }}
      transition={{ type: "spring", damping: 25, stiffness: 200 }}
      className="fixed inset-0 z-[300] flex flex-col"
      style={{ backgroundColor: "#F7F8FA" }}
    >
      {/* Status bar */}
      <div className="px-6 pt-3 pb-1 flex justify-between items-center" style={{ backgroundColor: "#F7F8FA", fontSize: "12px", color: "#8A8A8A" }}>
        <span>23:21</span>
        <div className="flex items-center gap-1">
          <span style={{ fontSize: "11px" }}>●●●●</span>
          <Wifi size={12} />
          <span>🔋</span>
        </div>
      </div>
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-3" style={{ backgroundColor: "#F7F8FA" }}>
        <button onClick={onBack} style={{ background: "none", border: "none", cursor: "pointer", padding: "4px" }}>
          <ArrowLeft size={20} style={{ color: "#2B2B2B" }} />
        </button>
        <h1 style={{ fontSize: "17px", fontWeight: 500, color: "#2B2B2B" }}>{title}</h1>
        <div style={{ width: 28 }} />
      </div>
      {/* Content */}
      <div className="flex-1 overflow-y-auto px-5 py-6">
        <div style={{ backgroundColor: "#FFFFFF", borderRadius: "12px", padding: "24px 20px" }}>
          <div style={{ fontSize: "14px", color: "#2B2B2B", lineHeight: 1.9, whiteSpace: "pre-wrap" }}>{content}</div>
        </div>
      </div>
    </motion.div>
  );
}

// ── User Agreement Content ──
const USER_AGREEMENT = `[知己魔镜]用户协议

欢迎您使用知己魔镜（以下简称"本平台"）提供的各项服务。本用户协议（以下简称"本协议"）是您与知己魔镜运营主体（以下简称"本平台运营方"）之间就您注册、登录、使用本平台服务所订立的具有法律约束力的契约。

在您注册成为本平台用户或使用本平台任何服务前，请务必仔细阅读并充分理解本协议的全部条款，特别是关于本平台运营方免责条款、知识产权、用户隐私保护、争议解决方式以及限制或免除责任的条款（相关条款可能以加粗、下划线等形式提示您重点关注）。您一旦点击"同意""注册"或实际使用本平台服务，即表示您已充分阅读、理解并接受本协议的全部内容，自愿与本平台运营方订立本协议，并同意受本协议约束。若您不同意本协议任何条款，请勿注册或使用本平台服务。

本平台运营方有权根据法律法规变化、业务发展需要及技术升级等情况，对本协议内容进行修改或更新。修改后的协议内容将通过本平台首页公告、弹窗提示等合理方式向您公示。若您在本协议修改或更新后继续使用本平台服务，即视为您已充分阅读、理解并接修改或更新后的协议内容；若您不同意修改或更新后的协议内容，请立即停止使用本平台服务。

一、服务内容
1.1 本平台提供智能化妆镜配套的皮肤检测、护肤建议、产品管理等服务。
1.2 本平台提供的AI分析结果仅供参考，不构成医疗建议。

二、用户行为规范
2.1 用户应提供真实、准确的注册信息。
2.2 用户不得利用本平台从事违法活动。
2.3 用户应妥善保管账号密码，因用户自身原因导致的损失由用户自行承担。

三、知识产权
3.1 本平台的所有内容（包括但不限于文字、图片、软件、音频等）均受知识产权法保护。
3.2 未经本平台书面授权，用户不得复制、传播本平台内容。`;

const PRIVACY_POLICY = `[知己魔镜]隐私政策

欢迎您使用知己魔镜（以下简称"本平台"）提供的各项服务。知己魔镜运营主体（以下简称"我们"）作为本平台的运营方，高度重视您的个人信息保护与隐私安全。本隐私政策旨在向您清晰说明我们在收集、使用、存储、共享、转让、公开披露及保护您个人信息的具体做法，以及您享有的相关权利。

在您注册、登录或使用本平台任何服务前，请务必仔细阅读并充分理解本隐私政策的全部内容，特别是以加粗形式提示的与您重大权益相关的条款。您一旦点击"同意""注册"或实际使用本平台服务，即表示您已充分阅读、理解并接受本隐私政策的全部约定，同意我们按照本隐私政策处理您的个人信息。若您不同意本隐私政策的任何内容，请立即停止注册或使用本平台服务。

一、政策概述
1.1 适用范围
本隐私政策适用于我们通过本平台（包括但不限于网站、移动应用程序、小程序等）向您提供的所有服务，以及在服务过程中对您个人信息的收集、使用、存储、共享、转让、公开披露等活动。

二、我们收集的信息
2.1 注册信息：手机号码、微信账号等。
2.2 设备信息：设备型号、操作系统、网络状态等。
2.3 皮肤检测数据：面部图像、皮肤分析结果等。
2.4 使用记录：功能使用频率、偏好设置等。

三、信息使用目的
3.1 提供核心服务功能。
3.2 改善产品体验和服务质量。
3.3 保障账户和平台安全。

四、信息保护
4.1 我们采用加密存储、访问控制等技术手段保护您的个人信息。
4.2 未经您的同意，我们不会向第三方披露您的个人信息。`;

// ── 2.5D Camera Illustration (two-point perspective, tilted 3D) ──
function Camera2_5D({ type = "camera" }: { type?: "camera" | "album" }) {
  const isAlbum = type === "album";
  return (
    <div style={{ width: 110, height: 100, position: "relative" }}>
      {/* Drop shadow */}
      <div style={{
        position: "absolute", bottom: -2, left: "50%", transform: "translateX(-50%) scaleY(0.3)",
        width: 70, height: 20, borderRadius: "50%",
        background: "rgba(107,79,63,0.12)", filter: "blur(6px)",
      }} />
      {/* Camera container – tilted two-point perspective */}
      <div style={{
        position: "absolute", top: 0, left: "50%",
        transform: "translateX(-50%) perspective(300px) rotateY(-18deg) rotateX(8deg) rotateZ(-3deg)",
        transformStyle: "preserve-3d",
        width: 82, height: 68,
      }}>
        {isAlbum ? (
          <>
            {/* Right side face */}
            <div style={{
              position: "absolute", top: 4, right: -6, width: 8, height: 58,
              background: "linear-gradient(180deg, #B8D4DC 0%, #9CC4D0 100%)",
              borderRadius: "0 10px 10px 0",
              transform: "perspective(200px) rotateY(30deg)", transformOrigin: "left center",
            }} />
            {/* Top face */}
            <div style={{
              position: "absolute", top: -7, left: 6, right: 6, height: 12,
              background: "linear-gradient(180deg, #D4EEF4 0%, #C0DDE6 100%)",
              borderRadius: "12px 12px 2px 2px",
              transform: "perspective(200px) rotateX(35deg)", transformOrigin: "bottom center",
            }} />
            {/* Front face */}
            <div style={{
              width: 82, height: 68, borderRadius: "16px",
              background: "linear-gradient(155deg, #D4EEF4 0%, #A8D4E0 50%, #8EC4D2 100%)",
              boxShadow: "0 8px 24px rgba(140,196,210,0.35), inset 0 1px 0 rgba(255,255,255,0.7), inset 0 -2px 4px rgba(0,0,0,0.04)",
              position: "relative", overflow: "hidden",
            }}>
              <div style={{
                position: "absolute", top: 0, left: 0, right: "40%", bottom: "50%",
                background: "linear-gradient(135deg, rgba(255,255,255,0.4) 0%, transparent 100%)",
                borderRadius: "16px 0 0 0",
              }} />
              <div style={{
                position: "absolute", top: 12, left: "50%", transform: "translateX(-50%)",
                width: 46, height: 34, borderRadius: "8px",
                background: "rgba(255,255,255,0.75)",
                boxShadow: "inset 0 1px 3px rgba(0,0,0,0.06)",
                display: "flex", alignItems: "center", justifyContent: "center", overflow: "hidden",
              }}>
                <svg width="38" height="26" viewBox="0 0 38 26" fill="none">
                  <path d="M0 20L10 11L17 18L24 9L38 20V26H0V20Z" fill="rgba(144,196,169,0.45)" />
                  <path d="M0 22L14 14L26 20L38 16V26H0V22Z" fill="rgba(144,196,169,0.25)" />
                  <circle cx="29" cy="7" r="3.5" fill="rgba(212,176,106,0.45)" />
                </svg>
              </div>
              <div style={{ position: "absolute", bottom: 9, left: "50%", transform: "translateX(-50%)", display: "flex", gap: 5 }}>
                <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: "rgba(255,255,255,0.7)" }} />
                <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: "rgba(255,255,255,0.45)" }} />
                <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: "rgba(255,255,255,0.3)" }} />
              </div>
            </div>
          </>
        ) : (
          <>
            {/* Right side face */}
            <div style={{
              position: "absolute", top: 4, right: -7, width: 9, height: 58,
              background: "linear-gradient(180deg, #E8AEA6 0%, #D4918A 100%)",
              borderRadius: "0 10px 10px 0",
              transform: "perspective(200px) rotateY(30deg)", transformOrigin: "left center",
            }} />
            {/* Top face */}
            <div style={{
              position: "absolute", top: -8, left: 6, right: 6, height: 13,
              background: "linear-gradient(180deg, #F8DBD6 0%, #F0C4BF 100%)",
              borderRadius: "12px 12px 2px 2px",
              transform: "perspective(200px) rotateX(35deg)", transformOrigin: "bottom center",
            }} />
            {/* Viewfinder bump */}
            <div style={{
              position: "absolute", top: -14, left: "50%", transform: "translateX(-50%)",
              width: 22, height: 12, borderRadius: "5px 5px 1px 1px",
              background: "linear-gradient(180deg, #F0C0BA 0%, #F3CFCB 100%)",
              boxShadow: "0 -1px 3px rgba(212,176,106,0.15)", zIndex: 2,
            }}>
              <div style={{
                position: "absolute", top: 3, left: "50%", transform: "translateX(-50%)",
                width: 10, height: 5, borderRadius: "2px", background: "rgba(255,255,255,0.5)",
              }} />
            </div>
            {/* Front face */}
            <div style={{
              width: 82, height: 68, borderRadius: "16px",
              background: "linear-gradient(155deg, #F8D8D3 0%, #F3CFCB 35%, #EBAEA8 100%)",
              boxShadow: "0 8px 24px rgba(235,174,168,0.35), inset 0 1px 0 rgba(255,255,255,0.7), inset 0 -2px 4px rgba(0,0,0,0.04)",
              position: "relative", overflow: "hidden",
            }}>
              {/* Shine */}
              <div style={{
                position: "absolute", top: 0, left: 0, right: "40%", bottom: "50%",
                background: "linear-gradient(135deg, rgba(255,255,255,0.45) 0%, transparent 100%)",
                borderRadius: "16px 0 0 0",
              }} />
              {/* Lens outer */}
              <div style={{
                position: "absolute", top: 11, left: "50%", transform: "translateX(-50%)",
                width: 40, height: 40, borderRadius: "50%",
                background: "rgba(255,255,255,0.85)",
                boxShadow: "inset 0 2px 6px rgba(0,0,0,0.08), 0 1px 3px rgba(212,176,106,0.15)",
                display: "flex", alignItems: "center", justifyContent: "center",
              }}>
                {/* Lens middle */}
                <div style={{
                  width: 30, height: 30, borderRadius: "50%",
                  background: "linear-gradient(145deg, #8B6F5F 0%, #6B4F3F 40%, #D4B06A 100%)",
                  boxShadow: "inset 0 2px 4px rgba(0,0,0,0.25), 0 0 6px rgba(212,176,106,0.2)",
                  display: "flex", alignItems: "center", justifyContent: "center",
                }}>
                  {/* Inner ring */}
                  <div style={{
                    width: 20, height: 20, borderRadius: "50%",
                    background: "linear-gradient(160deg, #5A3E30 0%, #7B5F4F 50%, #D4B06A 100%)",
                    boxShadow: "inset 0 1px 2px rgba(0,0,0,0.3)",
                    display: "flex", alignItems: "center", justifyContent: "center",
                  }}>
                    {/* Highlight pupil */}
                    <div style={{
                      width: 10, height: 10, borderRadius: "50%",
                      background: "radial-gradient(circle at 35% 35%, rgba(255,255,255,0.9) 0%, rgba(212,176,106,0.5) 50%, rgba(107,79,63,0.6) 100%)",
                    }} />
                  </div>
                </div>
              </div>
              {/* Flash */}
              <div style={{
                position: "absolute", top: 10, right: 10,
                width: 9, height: 9, borderRadius: "50%",
                background: "radial-gradient(circle, rgba(255,255,255,0.95) 30%, rgba(212,176,106,0.4) 100%)",
                boxShadow: "0 0 6px rgba(212,176,106,0.4)",
              }} />
              {/* Gold accent stripe */}
              <div style={{
                position: "absolute", bottom: 7, left: 14, right: 14, height: 2,
                background: "linear-gradient(90deg, transparent 0%, rgba(212,176,106,0.35) 30%, rgba(212,176,106,0.5) 50%, rgba(212,176,106,0.35) 70%, transparent 100%)",
                borderRadius: "1px",
              }} />
            </div>
          </>
        )}
      </div>
      {/* Floating gold sparkles */}
      <motion.div
        style={{ position: "absolute", top: 2, right: 8, zIndex: 5 }}
        animate={{ opacity: [0.3, 0.9, 0.3], scale: [0.7, 1.2, 0.7] }}
        transition={{ duration: 2.2, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={8} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div
        style={{ position: "absolute", bottom: 12, left: 6, zIndex: 5 }}
        animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.8, 1.1, 0.8] }}
        transition={{ duration: 2.8, delay: 0.7, repeat: Infinity, ease: "easeInOut" }}
      >
        <Sparkles size={6} style={{ color: "#D4B06A" }} />
      </motion.div>
    </div>
  );
}

// ── Permission Dialog (camera/album specific with illustration) ──
function PermissionIllustrationDialog({ type, onConfirm, onCancel }: {
  type: "camera" | "album";
  onConfirm: () => void;
  onCancel: () => void;
}) {
  const isCamera = type === "camera";
  const title = isCamera ? "✨ 相机召唤中 ✨" : "✨ 相册召唤中 ✨";
  const message = isCamera
    ? "魔镜需要使用你的相机权限，\n以提供拍摄和分析服务。"
    : "魔镜需要使用你的相册访问权限，\n以提供图片上传服务。";
  const confirmText = "马上唤醒";
  const cancelText = "先不开启";

  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      className="fixed inset-0 flex items-center justify-center z-[200]"
      style={{ backgroundColor: "rgba(0,0,0,0.4)" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0, y: 20 }}
        animate={{ scale: 1, opacity: 1, y: 0 }}
        exit={{ scale: 0.9, opacity: 0, y: 20 }}
        transition={{ type: "spring", damping: 22, stiffness: 200 }}
        className="mx-6 w-full max-w-sm"
        style={{ position: "relative" }}
      >
        {/* Camera illustration - protruding above the card */}
        <div style={{
          position: "relative", zIndex: 15,
          display: "flex", justifyContent: "center",
          marginBottom: -40,
        }}>
          <motion.div
            initial={{ y: -10, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            transition={{ delay: 0.15, duration: 0.4 }}
          >
            <Camera2_5D type={type} />
          </motion.div>
        </div>

        {/* Card */}
        <div style={{
          backgroundColor: "#FFFFFF",
          borderRadius: "24px",
          overflow: "hidden",
          boxShadow: "0 20px 60px rgba(0,0,0,0.15), 0 0 0 1px rgba(212,176,106,0.15)",
        }}>
          {/* Gradient background illustration (waves/mountains) */}
          <div style={{
            position: "relative",
            height: 80,
            overflow: "hidden",
            background: isCamera
              ? "linear-gradient(180deg, #FFF7F5 0%, #FFFFFF 100%)"
              : "linear-gradient(180deg, #F0F7FA 0%, #FFFFFF 100%)",
          }}>
            {/* Layered gradient waves */}
            <svg width="100%" height="80" viewBox="0 0 360 80" preserveAspectRatio="none" style={{ position: "absolute", bottom: 0, left: 0 }}>
              <defs>
                <linearGradient id="wave1" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor={isCamera ? "#F3CFCB" : "#D4E8ED"} stopOpacity="0.3" />
                  <stop offset="100%" stopColor={isCamera ? "#F3CFCB" : "#D4E8ED"} stopOpacity="0.05" />
                </linearGradient>
                <linearGradient id="wave2" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor={isCamera ? "#E8B4AE" : "#B8D4DC"} stopOpacity="0.2" />
                  <stop offset="100%" stopColor={isCamera ? "#E8B4AE" : "#B8D4DC"} stopOpacity="0.02" />
                </linearGradient>
              </defs>
              {/* Back mountain/wave */}
              <path d="M0 50 Q60 20 120 40 T240 30 T360 45 L360 80 L0 80Z" fill="url(#wave1)" />
              {/* Front wave */}
              <path d="M0 60 Q90 35 180 55 T360 50 L360 80 L0 80Z" fill="url(#wave2)" />
            </svg>
            {/* Floating sparkles in the background area */}
            <motion.div
              style={{ position: "absolute", top: 16, left: 40, zIndex: 5 }}
              animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.85, 1.15, 0.85] }}
              transition={{ duration: 3, repeat: Infinity, ease: "easeInOut" }}
            >
              <Sparkles size={9} style={{ color: "#D4B06A" }} />
            </motion.div>
            <motion.div
              style={{ position: "absolute", top: 22, right: 50, zIndex: 5 }}
              animate={{ opacity: [0.2, 0.65, 0.2], scale: [0.9, 1.1, 0.9] }}
              transition={{ duration: 3.5, delay: 0.8, repeat: Infinity, ease: "easeInOut" }}
            >
              <Sparkles size={7} style={{ color: "#D4B06A" }} />
            </motion.div>
          </div>

          {/* Content */}
          <div style={{ padding: "4px 28px 28px", textAlign: "center" }}>
            <h3 style={{
              fontSize: "18px", fontWeight: 600, color: "#2B2B2B",
              marginBottom: "14px",
            }}>{title}</h3>
            <p style={{
              fontSize: "14px", color: "#666666", lineHeight: 1.8,
              marginBottom: "28px", whiteSpace: "pre-line",
            }}>{message}</p>

            {/* Primary button */}
            <motion.button
              whileTap={{ scale: 0.95 }}
              onClick={onConfirm}
              className="w-full"
              style={{
                height: "44px", borderRadius: "8px",
                background: "#F3CFCB",
                border: "none",
                color: "#2B2B2B", fontSize: "16px", fontWeight: 500,
                cursor: "pointer",
                boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
                marginBottom: "14px",
              }}
            >{confirmText}</motion.button>

            {/* Text button */}
            <button
              onClick={onCancel}
              style={{
                background: "none", border: "none",
                color: "#999999", fontSize: "14px", fontWeight: 400,
                cursor: "pointer", padding: "4px 0",
              }}
            >{cancelText}</button>
          </div>
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── Battery Component ──
function Battery() {
  return (
    <div style={{ position: "relative", width: "48.656px", height: "22.667px" }}>
      <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 48.6561 22.6667">
        <g>
          <rect height="20.6667" opacity="0.35" rx="4.33333" stroke="white" strokeWidth="2" width="42" x="1" y="1" />
          <path d={svgPaths.pd6c7d00} fill="white" opacity="0.4" />
          <rect fill="white" height="14.6667" rx="2.66667" width="36" x="4" y="4" />
        </g>
      </svg>
    </div>
  );
}

// ── iOS Status Bar ──
function IOsStatusBar() {
  return (
    <div style={{ position: "absolute", left: 0, top: 0, width: "100%", height: "88px", backdropFilter: "blur(5px)", backgroundColor: "rgba(255,255,255,0)" }}>
      <p style={{ position: "absolute", left: "83px", top: "24px", fontFamily: "'PingFang SC', sans-serif", fontSize: "30px", fontWeight: 500, color: "white", letterSpacing: "-0.6px", whiteSpace: "nowrap" }}>23:21</p>
      <div style={{ position: "absolute", left: "662.67px", top: "30.67px" }}>
        <Battery />
      </div>
      <div style={{ position: "absolute", left: "622px", top: "30.66px", width: "30.667px", height: "21.999px" }}>
        <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 30.667 21.9991">
          <path d={svgPaths.p5fa3980} fill="white" />
        </svg>
      </div>
      <div style={{ position: "absolute", left: "578px", top: "31.33px", width: "34px", height: "21.334px" }}>
        <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 34 21.334">
          <path d={svgPaths.pa3e0100} fill="white" />
        </svg>
      </div>
    </div>
  );
}

// ── Scan QR Page (matching Figma design) ──
function ScanQRPage({ onBack, onScanSuccess }: { onBack: () => void; onScanSuccess: () => void }) {
  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      className="fixed inset-0 z-[200]"
      style={{ backgroundColor: "#040202" }}
    >
      {/* iOS Status Bar */}
      <IOsStatusBar />

      {/* Navigation Header */}
      <div style={{ position: "absolute", left: 0, top: "88px", width: "100%", height: "88px", backgroundColor: "rgba(255,255,255,0)" }}>
        <p style={{ position: "absolute", left: "50%", top: "24px", transform: "translateX(-50%)", fontFamily: "'PingFang SC', sans-serif", fontSize: "34px", fontWeight: 500, lineHeight: "42px", color: "white", textAlign: "center", whiteSpace: "nowrap" }}>扫一扫</p>
        <button onClick={onBack} style={{ position: "absolute", left: "32px", top: "27px", background: "none", border: "none", cursor: "pointer", padding: 0 }}>
          <svg style={{ display: "block", width: "18px", height: "34px" }} fill="none" preserveAspectRatio="none" viewBox="0 0 18 34">
            <path clipRule="evenodd" d={svgPaths.p32ab0f80} fill="white" fillRule="evenodd" />
          </svg>
        </button>
      </div>

      {/* QR Code Scan Area with Gradient Background */}
      <div style={{ position: "absolute", left: "104px", top: "352px", width: "542px", height: "486px", background: "linear-gradient(180deg, rgba(248,161,177,0) 15.226%, rgba(234,128,148,0.64) 100%)" }} />

      {/* Top-left corner bracket */}
      <div style={{ position: "absolute", left: "104px", top: "352px", width: "52px", height: "52px" }}>
        <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
          <path d="M52 0V10H10V52H0V0H52Z" fill="#EA8094" />
        </svg>
      </div>

      {/* Top-right corner bracket */}
      <div style={{ position: "absolute", left: "594px", top: "352px", width: "52px", height: "52px", transform: "scaleY(-1) rotate(180deg)" }}>
        <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
          <path d="M52 0V10H10V52H0V0H52Z" fill="#EA8094" />
        </svg>
      </div>

      {/* Bottom-right corner bracket */}
      <div style={{ position: "absolute", left: "594px", top: "844px", width: "52px", height: "52px", transform: "rotate(180deg)" }}>
        <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
          <path d="M52 0V10H10V52H0V0H52Z" fill="#EA8094" />
        </svg>
      </div>

      {/* Bottom-left corner bracket */}
      <div style={{ position: "absolute", left: "104px", top: "844px", width: "52px", height: "52px", transform: "scaleY(-1)" }}>
        <svg style={{ display: "block", width: "100%", height: "100%" }} fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
          <path d="M52 0V10H10V52H0V0H52Z" fill="#EA8094" />
        </svg>
      </div>

      {/* Horizontal pink line */}
      <div style={{ position: "absolute", left: "104px", top: "832px", width: "542px", height: "6px", backgroundColor: "#ea8094" }} />

      {/* Instruction text */}
      <p style={{ position: "absolute", left: "50%", top: "932px", transform: "translateX(-50%)", fontFamily: "'PingFang SC', sans-serif", fontSize: "28px", fontWeight: 400, lineHeight: "normal", color: "white", textAlign: "center", width: "448px" }}>
        扫描镜子底部二维码，绑定设备
      </p>

      {/* QR Code placeholder with clickable area */}
      <div 
        onClick={onScanSuccess}
        style={{ 
          position: "absolute", 
          left: "104px", 
          top: "1168px", 
          width: "542px", 
          height: "292px", 
          backgroundColor: "rgba(217,217,217,0.24)",
          cursor: "pointer",
          display: "flex",
          alignItems: "center",
          justifyContent: "center"
        }}
      >
        <p style={{ fontFamily: "'PingFang SC', sans-serif", fontSize: "36px", fontWeight: 600, lineHeight: "42px", color: "rgba(255,255,255,0.29)", textAlign: "center" }}>
          镜子二维码示意图
        </p>
      </div>

      {/* Scanning animation line */}
      <motion.div
        style={{
          position: "absolute", left: "104px", right: "104px", height: 3, zIndex: 10,
          background: "linear-gradient(90deg, transparent, rgba(234,128,148,0.9), rgba(234,128,148,0.9), transparent)",
          boxShadow: "0 0 16px rgba(234,128,148,0.6)",
          pointerEvents: "none",
        }}
        animate={{ top: ["358px", "832px", "358px"] }}
        transition={{ duration: 3, repeat: Infinity, ease: "easeInOut" }}
      />
    </motion.div>
  );
}

// ── Hotspot Connect Dialog (与魔镜绑定) ──
function HotspotConnectDialog({ onConfirm, onClose }: { onConfirm: () => void; onClose: () => void }) {
  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      transition={{ duration: 0.2 }}
      style={{
        position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.6)",
        zIndex: 300, display: "flex", alignItems: "center", justifyContent: "center", padding: "24px",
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
          position: "relative", width: "100%", maxWidth: "400px", maxHeight: "85vh",
          overflowY: "auto", backgroundColor: "#FFF6F4", borderRadius: "20px",
          padding: "32px 24px 24px", boxShadow: "0 8px 32px rgba(0,0,0,0.15)",
        }}
      >
        {/* Corner decorations */}
        <div style={{ position: "absolute", top: -1, left: -1, width: 20, height: 20, borderTop: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", top: -1, right: -1, width: 20, height: 20, borderTop: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", bottom: -1, left: -1, width: 20, height: 20, borderBottom: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", bottom: -1, right: -1, width: 20, height: 20, borderBottom: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", top: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: "#D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", bottom: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: "#D4B06A", pointerEvents: "none" }} />

        {/* Gold sparkles */}
        <motion.div style={{ position: "absolute", top: 12, right: 12, zIndex: 3, pointerEvents: "none" }} animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.85, 1.15, 0.85] }} transition={{ duration: 2.5, repeat: Infinity, ease: "easeInOut" }}>
          <Sparkles size={10} style={{ color: "#D4B06A" }} />
        </motion.div>
        <motion.div style={{ position: "absolute", bottom: 16, left: 14, zIndex: 3, pointerEvents: "none" }} animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.9, 1.1, 0.9] }} transition={{ duration: 3, delay: 1, repeat: Infinity, ease: "easeInOut" }}>
          <Sparkles size={8} style={{ color: "#D4B06A" }} />
        </motion.div>

        {/* Title */}
        <div style={{ textAlign: "center", marginBottom: "20px" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: "8px", marginBottom: "12px" }}>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
            <h2 style={{ fontSize: "20px", fontWeight: 600, color: "#2B2B2B", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.05em" }}>绑定魔镜</h2>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
          </div>
          <p style={{ fontSize: "14px", color: "#4F4F4F", lineHeight: "1.75", fontFamily: "'Noto Sans SC', sans-serif" }}>
            打开手机【设置】→ WiFi，点击连接魔镜热点
          </p>
        </div>

        {/* Mock WiFi list */}
        <div style={{
          backgroundColor: "#F2F2F7", borderRadius: "12px", overflow: "hidden",
          border: "1px solid #E5E5EA", marginBottom: "20px",
        }}>
          <div style={{ padding: "10px 16px 8px", fontSize: "12px", color: "#8E8E93", fontWeight: 500 }}>
            网络
          </div>
          {/* 魔镜 - highlighted */}
          <div style={{
            backgroundColor: "#FFFFFF", padding: "14px 16px",
            display: "flex", alignItems: "center", justifyContent: "space-between",
            borderBottom: "0.5px solid #E5E5EA",
          }}>
            <span style={{ fontSize: "17px", color: "#000000", fontWeight: 400 }}>魔镜</span>
            <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
              <Wifi size={16} style={{ color: "#007AFF" }} />
            </div>
          </div>
          {/* Other dimmed networks */}
          <div style={{
            backgroundColor: "#FFFFFF", padding: "14px 16px",
            display: "flex", alignItems: "center", justifyContent: "space-between",
            opacity: 0.45,
          }}>
            <span style={{ fontSize: "17px", color: "#000000", fontWeight: 400 }}>HomeWiFi_5G</span>
            <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
              <Wifi size={16} style={{ color: "#8E8E93" }} />
            </div>
          </div>
        </div>

        {/* Instruction text */}
        <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: "6px", marginBottom: "20px" }}>
          <p style={{ fontSize: "13px", color: "#8A8A8A", textAlign: "center", lineHeight: "1.6" }}>
            连接成功后，请点击下方按钮
          </p>
          <ChevronDown size={16} style={{ color: "#D4B06A" }} />
        </div>

        {/* Confirm button */}
        <button
          onClick={onConfirm}
          style={{
            width: "100%", padding: "14px", backgroundColor: "#F3CFCB", color: "#2B2B2B",
            fontSize: "16px", fontWeight: 500, border: "1px solid rgba(212,176,106,0.3)",
            borderRadius: "8px", cursor: "pointer",
            boxShadow: "0 2px 8px rgba(212,176,106,0.25), inset 0 1px 0 rgba(255,255,255,0.5)",
            transition: "all 0.2s",
          }}
          onMouseDown={(e) => { e.currentTarget.style.transform = "scale(0.98)"; }}
          onMouseUp={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
          onMouseLeave={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
        >
          <span style={{ fontFamily: "'Noto Sans SC', sans-serif", fontWeight: 500 }}>魔镜契约已建立，继续前行 ✨</span>
        </button>
      </motion.div>
    </motion.div>
  );
}

// ── Hotspot Check Inline Dialog ──
function HotspotCheckInlineDialog({ onRetry, onSuccess, skipSuccess = false }: { onRetry: () => void; onSuccess: () => void; skipSuccess?: boolean }) {
  const [isChecking, setIsChecking] = useState(true);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    // Simulate checking - randomly succeed or fail for demo
    const timer = setTimeout(() => {
      setIsChecking(false);
      // Simulate: 50% chance connected
      const isConnected = Math.random() > 0.5;
      setConnected(isConnected);
      if (isConnected) {
        if (skipSuccess) {
          setTimeout(onSuccess, 300);
        } else {
          setTimeout(onSuccess, 800);
        }
      }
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
        position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.6)",
        zIndex: 300, display: "flex", alignItems: "center", justifyContent: "center", padding: "24px",
      }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0, y: 20 }}
        animate={{ scale: 1, opacity: 1, y: 0 }}
        exit={{ scale: 0.9, opacity: 0, y: 20 }}
        transition={{ duration: 0.3, ease: [0.25, 0.8, 0.25, 1] }}
        style={{
          position: "relative", width: "100%", maxWidth: "400px",
          backgroundColor: "#FFF6F4", borderRadius: "20px",
          padding: "32px 24px 24px", boxShadow: "0 8px 32px rgba(0,0,0,0.15)",
        }}
      >
        {/* Corner decorations */}
        <div style={{ position: "absolute", top: -1, left: -1, width: 20, height: 20, borderTop: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", top: -1, right: -1, width: 20, height: 20, borderTop: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", bottom: -1, left: -1, width: 20, height: 20, borderBottom: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", bottom: -1, right: -1, width: 20, height: 20, borderBottom: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", top: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: "#D4B06A", pointerEvents: "none" }} />
        <div style={{ position: "absolute", bottom: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 6, height: 6, backgroundColor: "#D4B06A", pointerEvents: "none" }} />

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
              魔镜感应中...
            </div>
            <div style={{ fontSize: "14px", color: "#8A8A8A" }}>精灵正在与魔镜建立连接</div>
          </div>
        ) : connected ? (
          <div style={{ textAlign: "center", padding: "20px 0" }}>
            <CheckCircle2 size={48} style={{ color: "#90C4A9", marginBottom: "16px" }} />
            <div style={{ fontSize: "16px", fontWeight: 500, color: "#2B2B2B" }}>
              魔镜已感应到你 ✨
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
                未感应到魔镜热点
              </div>
              <div style={{ fontSize: "14px", color: "#666666", lineHeight: "1.6" }}>
                请确认已连接到���为<span style={{ fontWeight: 600, color: "#D4B06A" }}>"魔镜"</span>的热点
              </div>
            </div>
            <button
              onClick={onRetry}
              style={{
                width: "100%", padding: "14px", backgroundColor: "#F3CFCB", color: "#2B2B2B",
                fontSize: "16px", fontWeight: 500, border: "1px solid rgba(212,176,106,0.3)",
                borderRadius: "8px", cursor: "pointer",
                boxShadow: "0 2px 8px rgba(212,176,106,0.25)",
                transition: "all 0.2s",
              }}
              onMouseDown={(e) => { e.currentTarget.style.transform = "scale(0.98)"; }}
              onMouseUp={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
              onMouseLeave={(e) => { e.currentTarget.style.transform = "scale(1)"; }}
            >
              返回重新连接
            </button>
          </>
        )}
      </motion.div>
    </motion.div>
  );
}

// ── Connecting Mirror Dialog (3s auto-transition to WiFi Config) ──
function ConnectingMirrorDialog({ onComplete }: { onComplete: () => void }) {
  useEffect(() => {
    const timer = setTimeout(() => {
      onComplete();
    }, 3000); // 3 seconds
    return () => clearTimeout(timer);
  }, [onComplete]);

  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      className="fixed inset-0 flex items-center justify-center z-[200]"
      style={{ backgroundColor: "rgba(0,0,0,0.4)" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.9, opacity: 0 }}
        transition={{ type: "spring", damping: 22, stiffness: 200 }}
        className="mx-5 w-full max-w-sm"
        style={{
          backgroundColor: "#FFFFFF", borderRadius: "24px",
          padding: "40px 24px 32px", position: "relative", overflow: "visible",
          boxShadow: "0 20px 60px rgba(0,0,0,0.15), 0 0 0 1px rgba(212,176,106,0.15)",
        }}
      >
        <CornerLineDecor />
        <GoldSparkles />

        {/* Title */}
        <div style={{ textAlign: "center", marginBottom: 24, position: "relative", zIndex: 12 }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: 6, marginBottom: 6 }}>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
            <h2 style={{ fontSize: "20px", fontWeight: 600, color: "#2B2B2B", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.05em" }}>正在与魔镜连接中</h2>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
          </div>
          <p style={{ fontSize: "13px", color: "#8A8A8A" }}>建立魔法连接，请稍候...</p>
        </div>

        {/* Rotating WiFi Icon */}
        <div style={{ display: "flex", justifyContent: "center", marginBottom: 24, position: "relative", zIndex: 12 }}>
          <motion.div
            animate={{ rotate: 360 }}
            transition={{ duration: 2, repeat: Infinity, ease: "linear" }}
            style={{
              width: 80, height: 80, borderRadius: "50%",
              background: "linear-gradient(135deg, rgba(243,207,203,0.2) 0%, rgba(232,244,248,0.3) 100%)",
              display: "flex", alignItems: "center", justifyContent: "center",
              border: "2px solid rgba(212,176,106,0.3)",
              boxShadow: "0 4px 16px rgba(212,176,106,0.2)",
            }}
          >
            <Wifi size={36} style={{ color: "#D4B06A" }} strokeWidth={2} />
          </motion.div>
        </div>

        {/* Progress hint */}
        <div style={{ textAlign: "center", fontSize: "12px", color: "#AAAAAA", position: "relative", zIndex: 12 }}>
          魔法连接即将完成...
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── QR Code Bind Page ──
function QRCodeBindPage({ onBack, onSuccess }: { onBack: () => void; onSuccess: () => void }) {
  const [countdown, setCountdown] = useState(120); // 2 minutes
  const [binding, setBinding] = useState(false);

  // Countdown timer
  useEffect(() => {
    if (countdown <= 0) return;
    const timer = setInterval(() => {
      setCountdown((prev) => prev - 1);
    }, 1000);
    return () => clearInterval(timer);
  }, [countdown]);

  // Simulate binding detection
  useEffect(() => {
    // Simulate QR code scan and binding after 5 seconds
    const timer = setTimeout(() => {
      setBinding(true);
      setTimeout(() => {
        onSuccess();
      }, 1500);
    }, 5000);
    return () => clearTimeout(timer);
  }, [onSuccess]);

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, "0")}`;
  };

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      className="fixed inset-0 z-[200] flex items-center justify-center"
      style={{
        background: "radial-gradient(ellipse at center, rgba(75,40,90,0.95) 0%, rgba(25,15,35,0.98) 100%)",
      }}
    >
      {/* Floating particles */}
      <FloatingParticle x={15} y={20} delay={0} size={4} duration={3} />
      <FloatingParticle x={85} y={30} delay={0.5} size={3} duration={4} />
      <FloatingParticle x={25} y={70} delay={1} size={5} duration={3.5} />
      <FloatingParticle x={75} y={80} delay={1.5} size={4} duration={4} />

      {/* Back button */}
      <button
        onClick={onBack}
        className="absolute top-6 left-6 z-10 p-2 rounded-full transition-all"
        style={{ background: "rgba(255,255,255,0.1)", color: "#FFFFFF" }}
      >
        <ArrowLeft size={24} />
      </button>

      {/* Main content card */}
      <motion.div
        initial={{ scale: 0.9, opacity: 0 }}
        animate={{ scale: 1, opacity: 1 }}
        className="relative mx-6 max-w-md w-full p-8 rounded-3xl"
        style={{
          background: "linear-gradient(135deg, rgba(255,246,244,0.98) 0%, rgba(248,235,232,0.98) 100%)",
          boxShadow: "0 0 40px rgba(212,176,106,0.4), 0 8px 32px rgba(0,0,0,0.2)",
        }}
      >
        {/* Corner decorations */}
        <CornerLineDecor inset={16} size={32} color="rgba(212,176,106,0.6)" thickness={2} />
        <GoldSparkles />

        {/* Title */}
        <div className="text-center mb-8">
          <motion.h2
            initial={{ y: -10, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            transition={{ delay: 0.2 }}
            className="text-2xl font-semibold mb-2"
            style={{ color: "#2B2B2B", letterSpacing: "0.05em" }}
          >
            唤醒魔镜·签订契约
          </motion.h2>
          <p className="text-sm" style={{ color: "#6B4F3F", opacity: 0.8 }}>
            请使用微信扫描下方契约符文
          </p>
          <p className="text-xs mt-1" style={{ color: "#6B4F3F", opacity: 0.6 }}>
            将您的身份与魔镜绑定
          </p>
        </div>

        {/* QR Code area */}
        <motion.div
          initial={{ scale: 0.8, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          transition={{ delay: 0.3 }}
          className="relative mx-auto mb-6 p-6 rounded-2xl"
          style={{
            width: "280px",
            height: "280px",
            background: "#FFFFFF",
            boxShadow: "0 0 20px rgba(212,176,106,0.3), inset 0 0 0 2px rgba(243,207,203,0.5)",
          }}
        >
          {/* Inner corner decorations */}
          <CornerLineDecor inset={8} size={24} color="rgba(212,176,106,0.4)" thickness={1.5} />

          {/* QR Code placeholder with magical glow */}
          <div className="absolute inset-0 flex items-center justify-center">
            {!binding ? (
              <motion.div
                animate={{
                  boxShadow: [
                    "0 0 20px rgba(212,176,106,0.4)",
                    "0 0 40px rgba(212,176,106,0.6)",
                    "0 0 20px rgba(212,176,106,0.4)",
                  ],
                }}
                transition={{ duration: 2, repeat: Infinity }}
                className="w-48 h-48 rounded-xl flex items-center justify-center"
                style={{
                  background: "linear-gradient(135deg, #F3CFCB 0%, #F1E6E4 100%)",
                  border: "2px solid rgba(212,176,106,0.3)",
                }}
              >
                {/* Simulated QR code pattern */}
                <div className="grid grid-cols-8 gap-1 p-4">
                  {Array.from({ length: 64 }).map((_, i) => (
                    <div
                      key={i}
                      className="rounded-sm"
                      style={{
                        width: "8px",
                        height: "8px",
                        background: Math.random() > 0.5 ? "#2B2B2B" : "transparent",
                      }}
                    />
                  ))}
                </div>
              </motion.div>
            ) : (
              <motion.div
                initial={{ scale: 0.5, opacity: 0 }}
                animate={{ scale: 1, opacity: 1 }}
                className="flex flex-col items-center gap-3"
              >
                <CheckCircle2 size={64} style={{ color: "#90C4A9" }} />
                <p className="text-base font-medium" style={{ color: "#2B2B2B" }}>
                  契约已签订
                </p>
              </motion.div>
            )}
          </div>
        </motion.div>

        {/* Status info */}
        {!binding ? (
          <div className="text-center space-y-3">
            <div className="flex items-center justify-center gap-2">
              <Sparkles size={16} style={{ color: "#D4B06A" }} />
              <p className="text-sm" style={{ color: "#6B4F3F" }}>
                契约符文有效期：
                <span className="font-mono font-semibold ml-2" style={{ color: countdown < 30 ? "#F5A6A6" : "#2B2B2B" }}>
                  {formatTime(countdown)}
                </span>
              </p>
            </div>
            <p className="text-xs" style={{ color: "#6B4F3F", opacity: 0.7 }}>
              扫码后将自动完成绑定
            </p>
          </div>
        ) : (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            className="text-center"
          >
            <p className="text-sm font-medium" style={{ color: "#90C4A9" }}>
              正在建立魔法连接...
            </p>
          </motion.div>
        )}

        {/* Refresh button when countdown expires */}
        {countdown <= 0 && !binding && (
          <motion.button
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            whileTap={{ scale: 0.95 }}
            onClick={() => setCountdown(120)}
            className="mt-6 w-full py-3 rounded-lg font-medium"
            style={{
              background: "#F3CFCB",
              color: "#2B2B2B",
              border: "1.5px solid rgba(212,176,106,0.3)",
              boxShadow: "0 0 12px rgba(212,176,106,0.3)",
            }}
          >
            重新生成契约符文
          </motion.button>
        )}
      </motion.div>
    </motion.div>
  );
}

// ── WiFi Config Dialog (small modal) ──
function WifiConfigPage({ onBack, onConnect }: { onBack: () => void; onConnect: () => void }) {
  const [ssid, setSsid] = useState("");
  const [password, setPassword] = useState("");
  const [connecting, setConnecting] = useState(false);
  const [error, setError] = useState("");
  const [showDropdown, setShowDropdown] = useState(false);
  const [showSavedWifi, setShowSavedWifi] = useState(false);
  const [showFailureDialog, setShowFailureDialog] = useState(false);

  const DETECTED_WIFI = [
    { name: "MagicMirror_5G", signal: 3 },
    { name: "HomeWiFi-2.4G", signal: 2 },
    { name: "CMCC-Guest", signal: 1 },
    { name: "TP-Link_8F3A", signal: 2 },
  ];
  const SAVED_WIFI = [
    { name: "MagicMirror_5G" },
    { name: "HomeWiFi-2.4G" },
  ];

  const handleConnect = () => {
    if (!ssid.trim()) { setError("请选择一个WiFi网络"); return; }
    if (!password.trim()) { setError("请输入WiFi密码"); return; }
    setError("");
    setConnecting(true);
    // Simulate connection attempt - show failure dialog if connection fails
    setTimeout(() => {
      setConnecting(false);
      // Simulate a 50% chance of failure for demo purposes
      // In production, this would be based on actual connection status
      const shouldFail = Math.random() > 0.7;
      if (shouldFail) {
        setShowFailureDialog(true);
      } else {
        onConnect();
      }
    }, 2000);
  };

  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      className="fixed inset-0 flex items-center justify-center z-[200]"
      style={{ backgroundColor: "rgba(0,0,0,0.4)" }}
      onClick={onBack}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.9, opacity: 0 }}
        transition={{ type: "spring", damping: 22, stiffness: 200 }}
        className="mx-5 w-full max-w-sm"
        onClick={(e) => e.stopPropagation()}
        style={{
          backgroundColor: "#FFFFFF", borderRadius: "24px",
          padding: "28px 24px 24px", position: "relative", overflow: "visible",
          boxShadow: "0 20px 60px rgba(0,0,0,0.15), 0 0 0 1px rgba(212,176,106,0.15)",
        }}
      >
        <CornerLineDecor />
        <GoldSparkles />

        {/* Title */}
        <div style={{ textAlign: "center", marginBottom: 20, position: "relative", zIndex: 12 }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: 6, marginBottom: 6 }}>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
            <h2 style={{ fontSize: "20px", fontWeight: 600, color: "#2B2B2B", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.05em" }}>WiFi 配网</h2>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
          </div>
          <p style={{ fontSize: "13px", color: "#8A8A8A" }}>为魔镜编织连接这个世界的网络</p>
        </div>

        <div style={{ position: "relative", zIndex: 12 }}>
          {/* WiFi Name dropdown */}
          <div style={{ marginBottom: 14 }}>
            <label style={{ fontSize: "13px", fontWeight: 500, color: "#4F4F4F", marginBottom: 6, display: "block" }}>WiFi名称：</label>
            <div style={{ position: "relative" }}>
              <button
                onClick={() => { setShowDropdown(!showDropdown); setShowSavedWifi(false); }}
                style={{
                  width: "100%", height: 48, borderRadius: 12,
                  backgroundColor: "#FFF6F4", border: "1px solid #F1E6E4",
                  padding: "0 40px 0 16px", fontSize: "15px", color: ssid ? "#2B2B2B" : "#8A8A8A",
                  textAlign: "left", cursor: "pointer", display: "flex", alignItems: "center",
                }}
              >
                {ssid || "请选择一个WiFi网络"}
              </button>
              <ChevronDown size={18} style={{
                position: "absolute", right: 14, top: "50%", transform: `translateY(-50%) rotate(${showDropdown ? 180 : 0}deg)`,
                color: "#8A8A8A", transition: "transform 0.2s", pointerEvents: "none",
              }} />
              <AnimatePresence>
                {showDropdown && (
                  <motion.div
                    initial={{ opacity: 0, y: -4 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -4 }}
                    style={{
                      position: "absolute", top: "100%", left: 0, right: 0, marginTop: 4,
                      backgroundColor: "#FFFFFF", borderRadius: 12,
                      border: "1px solid #F1E6E4", boxShadow: "0 8px 24px rgba(0,0,0,0.08)",
                      zIndex: 20, maxHeight: 180, overflowY: "auto",
                    }}
                  >
                    {DETECTED_WIFI.map((wifi, i) => (
                      <button
                        key={wifi.name}
                        onClick={() => { setSsid(wifi.name); setShowDropdown(false); }}
                        style={{
                          width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
                          padding: "12px 16px", background: ssid === wifi.name ? "#FFF0ED" : "none",
                          border: "none", cursor: "pointer",
                          borderBottom: i < DETECTED_WIFI.length - 1 ? "1px solid #F5F5F5" : "none",
                          textAlign: "left",
                        }}
                      >
                        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                          <Wifi size={16} style={{ color: ssid === wifi.name ? "#F3CFCB" : "#8A8A8A" }} />
                          <span style={{ fontSize: "14px", color: ssid === wifi.name ? "#2B2B2B" : "#4F4F4F" }}>{wifi.name}</span>
                        </div>
                        <div style={{ display: "flex", gap: 2, alignItems: "flex-end" }}>
                          {[1, 2, 3].map((l) => (
                            <div key={l} style={{
                              width: 3, height: 4 + l * 4, borderRadius: 1,
                              backgroundColor: l <= wifi.signal ? "#90C4A9" : "#E0E0E0",
                            }} />
                          ))}
                        </div>
                      </button>
                    ))}
                  </motion.div>
                )}
              </AnimatePresence>
            </div>
          </div>

          {/* Password input */}
          <div style={{ marginBottom: 14 }}>
            <label style={{ fontSize: "13px", fontWeight: 500, color: "#4F4F4F", marginBottom: 6, display: "block" }}>WiFi密码：</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="请输入WiFi密码"
              style={{
                width: "100%", height: 48, borderRadius: 12,
                backgroundColor: "#FFF6F4", border: "1px solid #F1E6E4",
                padding: "0 16px", fontSize: "15px", color: "#2B2B2B",
                outline: "none", boxSizing: "border-box",
              }}
              onFocus={(e) => e.currentTarget.style.borderColor = "#F3CFCB"}
              onBlur={(e) => e.currentTarget.style.borderColor = "#F1E6E4"}
            />
          </div>

          {error && <p style={{ fontSize: "13px", color: "#F5A6A6", marginBottom: 8 }}>{error}</p>}

          {/* Connect button */}
          <motion.button
            whileTap={{ scale: 0.95 }}
            onClick={handleConnect}
            disabled={connecting}
            className="w-full"
            style={{
              height: 44, borderRadius: 8,
              background: "#F3CFCB", color: "#2B2B2B",
              fontSize: "15px", fontWeight: 500, border: "none",
              cursor: "pointer", boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
              marginBottom: 14, opacity: connecting ? 0.7 : 1,
            }}
          >{connecting ? "魔法连接中..." : "建立魔法连接"}</motion.button>

          {/* Saved WiFi */}
          <button
            onClick={() => { setShowSavedWifi(!showSavedWifi); setShowDropdown(false); }}
            style={{
              width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
              padding: "10px 0", background: "none", border: "none", cursor: "pointer",
              borderTop: "1px solid #F1E6E4",
            }}
          >
            <span style={{ fontSize: "14px", color: "#2B2B2B" }}>已保存的WiFi</span>
            <ChevronRight size={18} style={{
              color: "#8A8A8A", transform: `rotate(${showSavedWifi ? 90 : 0}deg)`, transition: "transform 0.2s",
            }} />
          </button>
          <AnimatePresence>
            {showSavedWifi && (
              <motion.div initial={{ height: 0, opacity: 0 }} animate={{ height: "auto", opacity: 1 }} exit={{ height: 0, opacity: 0 }} style={{ overflow: "hidden" }}>
                {SAVED_WIFI.map((wifi, i) => (
                  <button
                    key={wifi.name}
                    onClick={() => { setSsid(wifi.name); setShowSavedWifi(false); }}
                    style={{
                      width: "100%", display: "flex", alignItems: "center", gap: 10,
                      padding: "10px 8px", background: "none", border: "none", cursor: "pointer",
                      borderBottom: i < SAVED_WIFI.length - 1 ? "1px solid #F5F5F5" : "none",
                    }}
                  >
                    <Wifi size={16} style={{ color: "#90C4A9" }} />
                    <span style={{ fontSize: "14px", color: "#4F4F4F" }}>{wifi.name}</span>
                  </button>
                ))}
              </motion.div>
            )}
          </AnimatePresence>
        </div>

        {/* Skip text removed */}
      </motion.div>
    </motion.div>
  );
}

// ── Main Component ──
export function IntroScreen({ onComplete }: IntroScreenProps) {
  const [step, setStep] = useState<ScreenStep>("intro");
  const [phone, setPhone] = useState("");
  const [verifyCode, setVerifyCode] = useState("");
  const [agreed, setAgreed] = useState(false);
  const [countdown, setCountdown] = useState(0);
  const [error, setError] = useState("");
  const [phase, setPhase] = useState<"idle" | "zooming" | "opening" | "flash">("idle");

  const particles = useMemo(
    () => Array.from({ length: 40 }, (_, i) => ({
      id: i, x: Math.random() * 100, y: Math.random() * 100,
      delay: Math.random() * 5, size: 2 + Math.random() * 3, duration: 4 + Math.random() * 4,
    })), []
  );

  // Countdown for verification code
  useEffect(() => {
    if (countdown <= 0) return;
    const t = setTimeout(() => setCountdown(countdown - 1), 1000);
    return () => clearTimeout(t);
  }, [countdown]);

  const sendCode = () => {
    if (!phone.trim() || phone.length < 11) { setError("请输入正确的手机号"); return; }
    setError("");
    setCountdown(60);
  };

  const handleRegister = () => {
    if (!phone.trim() || phone.length < 11) { setError("请输入正确的手机号"); return; }
    if (!verifyCode.trim()) { setError("请输入验证码"); return; }
    if (!agreed) { setError("请先同意用户协议和隐私政策"); return; }
    setError("");
    setStep("hotspot-connect");
  };

  const handleWechatRegister = () => {
    // Show QR code binding page
    setStep("qrcode-bind");
  };

  const startDoorAnimation = () => {
    setStep("animating");
    setTimeout(() => setPhase("zooming"), 100);
    setTimeout(() => setPhase("opening"), 1200);
    setTimeout(() => setPhase("flash"), 2800);
    setTimeout(() => onComplete(), 3400);
  };

  const handlePermissionAgree = () => {};
  const handlePermissionDeny = () => {};

  const isAnimating = phase !== "idle";
  const showDoor = step === "intro" || step === "animating";

  return (
    <div className="fixed inset-0 overflow-hidden font-sans" style={{ background: "#050A14" }}>
      {/* ── DOOR SCENE ── */}
      <motion.div
        className="absolute inset-0"
        initial={{ scale: 1 }}
        animate={isAnimating ? { scale: [1, 2.5, 12], transition: { duration: 3.5, times: [0, 0.4, 1], ease: "easeInOut" } } : { scale: 1 }}
        style={{ transformOrigin: "50% 60%", willChange: "transform" }}
      >
        <div className="absolute inset-0">
          <img
            src="https://images.unsplash.com/photo-1626736692026-fe090cf3fe98?crop=entropy&cs=tinysrgb&fit=max&fm=jpg&ixid=M3w3Nzg4Nzd8MHwxfHNlYXJjaHwxfHxldGhlcmVhbCUyMHN0YXJyeSUyMHNreSUyMHNvZnQlMjBsaWdodCUyMG15c3RpY2FsJTIwZG9vciUyMGZhbnRhc3klMjBsaWdodHxlbnwxfHx8fDE3NzE5MTcwNzB8MA&ixlib=rb-4.1.0&q=80&w=1080"
            alt="Mystical Sky" className="absolute inset-0 w-full h-full object-cover"
            style={{ filter: "brightness(0.6) contrast(1.1)" }}
          />
          <div className="absolute inset-0" style={{ background: "linear-gradient(to bottom, rgba(5,10,20,0.3) 0%, rgba(5,10,20,0.8) 100%)" }} />
        </div>
        <div className="absolute inset-0 pointer-events-none">
          {particles.map((p) => <FloatingParticle key={p.id} {...p} />)}
        </div>
        {/* Door */}
        <div className="absolute inset-0 flex items-center justify-center" style={{ paddingBottom: "5%" }}>
          <div className="relative" style={{ width: 280, height: 500 }}>
            <motion.div className="absolute pointer-events-none" style={{ inset: "-80px", background: "radial-gradient(circle, rgba(242,196,179,0.3) 0%, transparent 70%)", filter: "blur(30px)" }}
              animate={{ opacity: phase === "opening" ? [0.5, 1, 0] : 0.5, scale: phase === "opening" ? 1.5 : 1 }}
              transition={{ duration: 1.5 }}
            />
            <motion.div className="absolute inset-0" style={{ background: "white", borderRadius: "140px 140px 0 0" }}
              animate={{ opacity: phase === "opening" ? [0, 1] : 0 }}
              transition={{ duration: 0.5, delay: 0.8 }}
            />
            <div className="absolute inset-0" style={{ perspective: "1200px", perspectiveOrigin: "50% 50%" }}>
              <motion.div className="absolute left-0 top-0 h-full w-1/2 origin-left"
                style={{ background: "linear-gradient(135deg, rgba(255,255,255,0.15), rgba(255,255,255,0.05))", backdropFilter: "blur(10px)", borderRight: "1px solid rgba(255,255,255,0.2)", borderRadius: "140px 0 0 0", boxShadow: "inset 2px 0 10px rgba(255,255,255,0.1)" }}
                animate={phase === "opening" ? { rotateY: -100 } : { rotateY: 0 }}
                transition={{ duration: 2, ease: "easeInOut" }}
              >
                <div className="absolute inset-2 border border-white/20 rounded-tl-[135px]" />
                <div className="absolute right-4 top-1/2 w-2 h-16 bg-white/30 rounded-full shadow-lg" />
              </motion.div>
              <motion.div className="absolute right-0 top-0 h-full w-1/2 origin-right"
                style={{ background: "linear-gradient(225deg, rgba(255,255,255,0.15), rgba(255,255,255,0.05))", backdropFilter: "blur(10px)", borderLeft: "1px solid rgba(255,255,255,0.2)", borderRadius: "0 140px 0 0", boxShadow: "inset -2px 0 10px rgba(255,255,255,0.1)" }}
                animate={phase === "opening" ? { rotateY: 100 } : { rotateY: 0 }}
                transition={{ duration: 2, ease: "easeInOut" }}
              >
                <div className="absolute inset-2 border border-white/20 rounded-tr-[135px]" />
                <div className="absolute left-4 top-1/2 w-2 h-16 bg-white/30 rounded-full shadow-lg" />
              </motion.div>
            </div>
            <div className="absolute inset-0 pointer-events-none border-[12px] border-white/10 rounded-t-[150px] shadow-2xl" />
          </div>
        </div>
      </motion.div>

      {/* ── UI Layer ── */}
      <AnimatePresence>
        {step === "intro" && !isAnimating && (
          <motion.div
            initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, scale: 0.95 }}
            transition={{ duration: 0.8, delay: 0.5 }}
            className="absolute inset-0 flex flex-col items-center justify-center z-50 pointer-events-none"
          >
            <div className="mb-20 text-center pointer-events-auto">
              <h1 className="tracking-[0.2em] text-white drop-shadow-lg" style={{ fontSize: "48px", fontWeight: 400, textShadow: "0 0 20px rgba(242,196,179,0.5)", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.25em" }}>魔镜</h1>
              <p className="mt-4 tracking-[0.3em] text-white/70 uppercase" style={{ fontSize: "13px", fontFamily: "'Inter', sans-serif", letterSpacing: "0.25em" }}>Magic Mirror Skin Lab</p>
            </div>
            <div className="w-full max-w-sm px-8 space-y-5 pointer-events-auto">
              <motion.button
                whileTap={{ scale: 0.95 }}
                onClick={handleWechatRegister}
                className="w-full flex items-center justify-center gap-3 relative overflow-hidden group"
                style={{ height: "48px", borderRadius: "24px", background: "rgba(94, 196, 126, 0.85)", color: "#FFFFFF", fontSize: "15px", fontWeight: 500, border: "none", cursor: "pointer" }}
              >
                <div className="absolute inset-0 bg-white/10 opacity-0 group-hover:opacity-100 transition-opacity" />
                <MessageCircle size={20} fill="white" />
                <span className="tracking-wide">微信激活</span>
              </motion.button>
              <motion.button
                whileTap={{ scale: 0.95 }}
                onClick={() => setStep("register-phone")}
                className="w-full flex items-center justify-center gap-3 relative overflow-hidden group"
                style={{ height: "48px", borderRadius: "24px", background: "#F3CFCB", color: "#2B2B2B", fontSize: "15px", fontWeight: 500, border: "none", cursor: "pointer", boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)" }}
              >
                <div className="absolute inset-0 bg-white/10 opacity-0 group-hover:opacity-100 transition-opacity" />
                <Smartphone size={20} />
                <span className="tracking-wide">手机号激活</span>
              </motion.button>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── QR Code Bind Page ── */}
      <AnimatePresence>
        {step === "qrcode-bind" && (
          <QRCodeBindPage
            onBack={() => setStep("intro")}
            onSuccess={() => setStep("hotspot-connect")}
          />
        )}
      </AnimatePresence>

      {/* ── Phone Registration Modal ── */}
      <AnimatePresence>
        {step === "register-phone" && (
          <motion.div
            initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
            className="fixed inset-0 flex items-center justify-center z-[200]"
            style={{ backgroundColor: "rgba(0,0,0,0.5)" }}
          >
            <motion.div
              initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.9, opacity: 0 }}
              transition={{ type: "spring", damping: 25, stiffness: 200 }}
              className="w-full max-w-sm mx-6"
              style={{
                backgroundColor: "#FFFFFF", borderRadius: "24px",
                padding: "32px 24px 32px",
                background: "linear-gradient(180deg, #FFF7F5 0%, #FFFFFF 30%)",
                boxShadow: "0 20px 60px rgba(0,0,0,0.25)",
                maxHeight: "85vh", overflowY: "auto",
                position: "relative", overflow: "hidden",
                border: "1px solid rgba(212,176,106,0.25)",
              }}
            >
              <CornerLineDecor inset={12} />
              <GoldSparkles />
              {/* Close button */}
              <div className="flex justify-end" style={{ marginBottom: "8px", position: "relative", zIndex: 12 }}>
                <button onClick={() => setStep("intro")} style={{ background: "none", border: "none", cursor: "pointer", padding: "4px", color: "#8A8A8A" }}>
                  <X size={20} />
                </button>
              </div>

              <h2 style={{ fontSize: "22px", fontWeight: 600, color: "#2B2B2B", marginBottom: "6px", textAlign: "center", position: "relative", zIndex: 12, fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.05em" }}>欢迎来到魔镜世界</h2>
              <p style={{ fontSize: "13px", color: "#8A8A8A", marginBottom: "28px", textAlign: "center", position: "relative", zIndex: 12, fontFamily: "'Noto Sans SC', sans-serif" }}>请输入手机号，激活你的魔法身份</p>

              <div className="space-y-5" style={{ position: "relative", zIndex: 12 }}>
                {/* Phone input */}
                <div>
                  <input
                    type="tel"
                    value={phone}
                    onChange={(e) => setPhone(e.target.value.replace(/\D/g, "").slice(0, 11))}
                    placeholder="请输入手机号"
                    style={{
                      width: "100%", height: "52px", borderRadius: "12px",
                      backgroundColor: "#FFF6F4", border: "1px solid #F1E6E4",
                      padding: "0 16px", fontSize: "16px", color: "#2B2B2B",
                      outline: "none",
                    }}
                    onFocus={(e) => e.currentTarget.style.borderColor = "#F3CFCB"}
                    onBlur={(e) => e.currentTarget.style.borderColor = "#F1E6E4"}
                  />
                </div>

                {/* Verification code */}
                <div className="flex gap-3">
                  <input
                    type="text"
                    value={verifyCode}
                    onChange={(e) => setVerifyCode(e.target.value.replace(/\D/g, "").slice(0, 6))}
                    placeholder="请输入验证码"
                    style={{
                      flex: 1, height: "52px", borderRadius: "12px",
                      backgroundColor: "#FFF6F4", border: "1px solid #F1E6E4",
                      padding: "0 16px", fontSize: "16px", color: "#2B2B2B",
                      outline: "none",
                    }}
                    onFocus={(e) => e.currentTarget.style.borderColor = "#F3CFCB"}
                    onBlur={(e) => e.currentTarget.style.borderColor = "#F1E6E4"}
                  />
                  <motion.button
                    whileTap={{ scale: 0.95 }}
                    onClick={sendCode}
                    disabled={countdown > 0}
                    style={{
                      flexShrink: 0, padding: "0 16px", height: "52px",
                      borderRadius: "12px", background: "none",
                      border: "none", cursor: countdown > 0 ? "default" : "pointer",
                      color: countdown > 0 ? "#8A8A8A" : "#D77C8F",
                      fontSize: "14px", fontWeight: 500, whiteSpace: "nowrap",
                    }}
                  >
                    {countdown > 0 ? `${countdown}s` : "发送验证码"}
                  </motion.button>
                </div>

                {error && <p style={{ fontSize: "13px", color: "#F5A6A6" }}>{error}</p>}

                {/* Register button */}
                <motion.button
                  whileTap={{ scale: 0.95 }}
                  onClick={handleRegister}
                  className="w-full"
                  style={{
                    height: "52px", borderRadius: "12px",
                    background: "#F3CFCB", color: "#2B2B2B",
                    fontSize: "16px", fontWeight: 500, border: "none",
                    cursor: "pointer", boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
                    marginTop: "12px",
                  }}
                >激活</motion.button>
              </div>

              {/* Agreement */}
              <div className="flex items-start gap-2 mt-8" style={{ paddingTop: "8px", position: "relative", zIndex: 12 }}>
                <button
                  onClick={() => setAgreed(!agreed)}
                  style={{
                    width: "18px", height: "18px", borderRadius: "4px", flexShrink: 0, marginTop: "1px",
                    border: agreed ? "none" : "1.5px solid #CCCCCC",
                    backgroundColor: agreed ? "#F3CFCB" : "#FFFFFF",
                    display: "flex", alignItems: "center", justifyContent: "center",
                    cursor: "pointer",
                  }}
                >
                  {agreed && <span style={{ color: "#FFFFFF", fontSize: "12px", fontWeight: 700 }}>✓</span>}
                </button>
                <p style={{ fontSize: "12px", color: "#8A8A8A", lineHeight: 1.6 }}>
                  我已阅读并同意
                  <button onClick={() => setStep("user-agreement")} style={{ background: "none", border: "none", color: "#D77C8F", cursor: "pointer", fontSize: "12px", padding: 0 }}>《用户协议》</button>
                  和
                  <button onClick={() => setStep("privacy-policy")} style={{ background: "none", border: "none", color: "#D77C8F", cursor: "pointer", fontSize: "12px", padding: 0 }}>《隐私政策》</button>
                </p>
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── Legal Pages ── */}
      <AnimatePresence>
        {step === "user-agreement" && (
          <LegalPage title="用户协议" content={USER_AGREEMENT} onBack={() => setStep("register-phone")} />
        )}
        {step === "privacy-policy" && (
          <LegalPage title="隐私政策" content={PRIVACY_POLICY} onBack={() => setStep("register-phone")} />
        )}
      </AnimatePresence>

      {/* ── Permission Dialogs ── */}
      <AnimatePresence>
        {step === "permission-wifi" && (
          <ConfirmDialog
            title="温馨提示"
            message={"设备：魔镜 申请接入同意无线局域网络"}
            onConfirm={handlePermissionAgree}
            onCancel={handlePermissionDeny}
          />
        )}
      </AnimatePresence>

      {/* ── Hotspot Connect Dialog ── */}
      <AnimatePresence>
        {step === "hotspot-connect" && (
          <HotspotConnectDialog
            onConfirm={() => setStep("connecting-mirror")}
            onClose={() => setStep("register-phone")}
          />
        )}
      </AnimatePresence>

      {/* ── Hotspot Check Dialog ── */}
      <AnimatePresence>
        {step === "hotspot-check" && (
          <HotspotCheckInlineDialog
            onRetry={() => {
              setStep("hotspot-connect");
            }}
            onSuccess={() => setStep("connecting-mirror")}
            skipSuccess={true}
          />
        )}
      </AnimatePresence>

      {/* ── Connecting Mirror Dialog ── */}
      <AnimatePresence>
        {step === "connecting-mirror" && (
          <ConnectingMirrorDialog onComplete={() => setStep("wifi-config")} />
        )}
      </AnimatePresence>

      {/* ── WiFi Config Page ── */}
      <AnimatePresence>
        {step === "wifi-config" && (
          <WifiConfigPage
            onBack={() => setStep("hotspot-connect")}
            onConnect={() => {
              setStep("bind-success");
            }}
          />
        )}
      </AnimatePresence>

      {/* Device binding dialog removed */}

      {/* ── Bind Success ── */}
      <AnimatePresence>
        {step === "bind-success" && (
          <StatusDialog
            icon={<CheckCircle2 size={48} style={{ color: "#90C4A9" }} />}
            message="主人，你的专属魔镜已就位"
            subMessage="现在，让我们开启魔镜肌肤秘典吧！"
            buttonText="唤醒魔镜世界"
            onButton={startDoorAnimation}
            celebrate
          />
        )}
      </AnimatePresence>

      {/* ── Bind Failures ── */}
      <AnimatePresence>
        {step === "bind-fail-already" && (
          <StatusDialog
            icon={<XCircle size={48} style={{ color: "#F5A6A6" }} />}
            message="此镜已与其他主人建立契约"
            subMessage="请解除绑定或更换魔镜设备"
            buttonText="返回"
            onButton={() => setStep("wifi-config")}
            onClose={() => setStep("wifi-config")}
          />
        )}
        {step === "bind-fail-offline" && (
          <StatusDialog
            icon={<motion.div animate={{ rotate: 360 }} transition={{ duration: 1.5, repeat: Infinity, ease: "linear" }}><Loader2 size={48} style={{ color: "#F3CFCB" }} /></motion.div>}
            message="魔镜信号已离线，请重新唤醒连接"
            buttonText="重试"
            onButton={() => setStep("wifi-config")}
            onClose={() => setStep("wifi-config")}
          />
        )}
        {step === "bind-fail-network" && (
          <StatusDialog
            icon={<XCircle size={48} style={{ color: "#F5A6A6" }} />}
            message="魔镜尚未接入网络，请检查连接后继续"
            buttonText="继续"
            onButton={() => setStep("wifi-config")}
          />
        )}
      </AnimatePresence>

      {/* Flash Transition */}
      {phase === "flash" && (
        <motion.div className="absolute inset-0 bg-white z-[100]" initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ duration: 0.5 }} />
      )}
    </div>
  );
}