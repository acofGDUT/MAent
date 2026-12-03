import { useState, useEffect } from "react";
import { motion, AnimatePresence } from "motion/react";
import {
  User,
  Settings,
  Bell,
  ChevronRight,
  ChevronLeft,
  ChevronDown,
  LogOut,
  Smartphone,
  Sparkles,
  X,
  XCircle,
  ShieldCheck,
  KeyRound,
  UserCog,
  Camera,
  Image as ImageIcon,
  MoreVertical,
  Edit2,
  Battery,
  Sun,
  Volume2,
  Wifi,
  UserCircle,
  Clock,
} from "lucide-react";
import fairyImg from "figma:asset/5d4fddad93d27d320f58453e2e5ce1f7850d2aa7.png";
import shieldImg from "figma:asset/ae4ab0b8a803baccdbdbd30162c131971f66c4c8.png";
import { ImageWithFallback } from "./figma/ImageWithFallback";

// ── Shared Sub-Page Header ──
function SubPageHeader({ title, onBack }: { title: string; onBack: () => void }) {
  return (
    <div style={{
      display: "flex", alignItems: "center", justifyContent: "center",
      position: "relative", padding: "14px 16px",
      borderBottom: "1px solid #F1E6E4", backgroundColor: "#FFF6F4",
    }}>
      <button onClick={onBack} style={{
        position: "absolute", left: 16, top: "50%", transform: "translateY(-50%)",
        background: "none", border: "none", cursor: "pointer", padding: 0,
        display: "flex", alignItems: "center",
      }}>
        <ChevronLeft size={22} strokeWidth={2} style={{ color: "#2B2B2B" }} />
      </button>
      <span style={{ fontSize: "17px", fontWeight: 600, color: "#2B2B2B" }}>{title}</span>
    </div>
  );
}

// ── Shared row item ──
function RowItem({ label, value, onClick, isLast, rightElement }: {
  label: string; value?: string; onClick?: () => void; isLast?: boolean;
  rightElement?: React.ReactNode;
}) {
  return (
    <motion.button
      whileTap={{ scale: 0.98 }}
      onClick={onClick}
      style={{
        width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
        padding: "16px 20px", background: "none", border: "none", cursor: "pointer",
        borderBottom: isLast ? "none" : "1px solid #F1E6E4", textAlign: "left",
      }}
    >
      <span style={{ fontSize: "15px", fontWeight: 400, color: "#2B2B2B" }}>{label}</span>
      <div style={{ display: "flex", alignItems: "center", gap: 6 }}>
        {rightElement}
        {value && <span style={{ fontSize: "14px", color: "#8A8A8A" }}>{value}</span>}
        <ChevronRight size={16} style={{ color: "#CCCCCC" }} />
      </div>
    </motion.button>
  );
}

// ── Confirm Dialog ──
function ConfirmDialog({ title, message, cancelText, confirmText, onCancel, onConfirm, confirmDanger }: {
  title: string; message: string; cancelText: string; confirmText: string;
  onCancel: () => void; onConfirm: () => void; confirmDanger?: boolean;
}) {
  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      style={{ position: "fixed", inset: 0, zIndex: 500, display: "flex", alignItems: "center", justifyContent: "center", backgroundColor: "rgba(0,0,0,0.35)" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.9, opacity: 0 }}
        style={{
          width: "80%", maxWidth: 320, backgroundColor: "#FFFFFF", borderRadius: 16,
          padding: "28px 24px 24px", textAlign: "center",
        }}
      >
        <h3 style={{ fontSize: "18px", fontWeight: 600, color: "#2B2B2B", marginBottom: 12 }}>{title}</h3>
        <p style={{ fontSize: "14px", color: "#4F4F4F", lineHeight: 1.6, marginBottom: 24 }}>{message}</p>
        <div style={{ display: "flex", gap: 12 }}>
          <motion.button
            whileTap={{ scale: 0.95 }}
            onClick={onCancel}
            style={{
              flex: 1, height: 44, borderRadius: 22, border: "1px solid #F1E6E4",
              backgroundColor: "#FFFFFF", fontSize: "15px", fontWeight: 500, color: "#2B2B2B", cursor: "pointer",
            }}
          >{cancelText}</motion.button>
          <motion.button
            whileTap={{ scale: 0.95 }}
            onClick={onConfirm}
            style={{
              flex: 1, height: 44, borderRadius: 22, border: "none",
              background: confirmDanger ? "#F5A6A6" : "#F3CFCB",
              fontSize: "15px", fontWeight: 500, color: confirmDanger ? "#FFFFFF" : "#2B2B2B", cursor: "pointer",
              boxShadow: confirmDanger ? "0 0 8px rgba(245,166,166,0.3)" : "0 0 8px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
            }}
          >{confirmText}</motion.button>
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── Error Dialog (device already bound) ──
function ErrorDialog({ message, onClose }: { message: string; onClose: () => void }) {
  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      style={{ position: "fixed", inset: 0, zIndex: 500, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", backgroundColor: "rgba(0,0,0,0.35)" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }}
        style={{
          width: "80%", maxWidth: 320, backgroundColor: "#FFFFFF", borderRadius: 16,
          padding: "32px 24px 28px", textAlign: "center", position: "relative",
        }}
      >
        <button onClick={onClose} style={{
          position: "absolute", top: 12, right: 12, background: "none", border: "none", cursor: "pointer", padding: 0,
        }}>
          <X size={18} style={{ color: "#8A8A8A" }} />
        </button>
        <div style={{
          width: 48, height: 48, borderRadius: "50%", backgroundColor: "#FFF0ED",
          display: "flex", alignItems: "center", justifyContent: "center", margin: "0 auto 12px",
        }}>
          <XCircle size={28} style={{ color: "#F5A6A6" }} />
        </div>
        <p style={{ fontSize: "14px", color: "#4F4F4F", lineHeight: 1.6 }}>{message}</p>
      </motion.div>
    </motion.div>
  );
}

// ── 个人档案 Sub-Page ──
function ProfileDetailPage({ onBack }: { onBack: () => void }) {
  const [nickname, setNickname] = useState("冒泡的鱼儿");
  const [birthday, setBirthday] = useState("1990-01-08");
  const [showAvatarSheet, setShowAvatarSheet] = useState(false);
  const [showNicknameEdit, setShowNicknameEdit] = useState(false);
  const [showBirthdayPicker, setShowBirthdayPicker] = useState(false);

  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 200, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title="个人档案" onBack={onBack} />
      <div style={{ padding: "16px", flex: 1 }}>
        {/* Avatar row */}
        <div style={{ backgroundColor: "#FFFFFF", borderRadius: 12, overflow: "hidden", marginBottom: 12 }}>
          <motion.button whileTap={{ scale: 0.98 }} onClick={() => setShowAvatarSheet(true)} style={{
            width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
            padding: "16px 20px", background: "none", border: "none", cursor: "pointer",
          }}>
            <span style={{ fontSize: "15px", fontWeight: 400, color: "#2B2B2B" }}>我的头像</span>
            <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
              <div style={{
                width: 48, height: 48, borderRadius: "50%", overflow: "hidden",
                border: "2px solid #F3CFCB",
              }}>
                <img src={fairyImg} alt="avatar" style={{ width: "100%", height: "100%", objectFit: "cover" }} />
              </div>
              <ChevronRight size={16} style={{ color: "#CCCCCC" }} />
            </div>
          </motion.button>
        </div>
        {/* Name & Birthday */}
        <div style={{ backgroundColor: "#FFFFFF", borderRadius: 12, overflow: "hidden" }}>
          <RowItem label="我的昵称" value={nickname} onClick={() => setShowNicknameEdit(true)} />
          <RowItem label="我的生日" value={birthday} onClick={() => setShowBirthdayPicker(true)} isLast />
        </div>
      </div>

      {/* Avatar Action Sheet */}
      <AnimatePresence>
        {showAvatarSheet && (
          <motion.div
            initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
            onClick={() => setShowAvatarSheet(false)}
            style={{ position: "fixed", inset: 0, zIndex: 300, backgroundColor: "rgba(0,0,0,0.35)", display: "flex", alignItems: "flex-end", justifyContent: "center" }}
          >
            <motion.div
              initial={{ y: "100%" }} animate={{ y: 0 }} exit={{ y: "100%" }}
              transition={{ type: "spring", damping: 28, stiffness: 300 }}
              onClick={(e) => e.stopPropagation()}
              style={{ width: "100%", maxWidth: 420, backgroundColor: "#FFFFFF", borderRadius: "16px 16px 0 0", padding: "8px 0 24px", paddingBottom: "max(24px, env(safe-area-inset-bottom))" }}
            >
              {/* Handle */}
              <div style={{ display: "flex", justifyContent: "center", padding: "8px 0 12px" }}>
                <div style={{ width: 36, height: 4, borderRadius: 2, backgroundColor: "#E0E0E0" }} />
              </div>
              {/* Camera option */}
              <motion.button whileTap={{ scale: 0.97 }} onClick={() => setShowAvatarSheet(false)}
                style={{
                  width: "100%", display: "flex", alignItems: "center", gap: 14,
                  padding: "14px 24px", background: "none", border: "none", cursor: "pointer",
                  borderBottom: "1px solid #F1E6E4",
                }}>
                <div style={{
                  width: 40, height: 40, borderRadius: "50%",
                  backgroundColor: "rgba(243,207,203,0.15)",
                  display: "flex", alignItems: "center", justifyContent: "center",
                }}>
                  <Camera size={20} strokeWidth={2} style={{ color: "#F3CFCB" }} />
                </div>
                <span style={{ fontSize: "16px", color: "#2B2B2B" }}>拍照上传</span>
              </motion.button>
              {/* Album option */}
              <motion.button whileTap={{ scale: 0.97 }} onClick={() => setShowAvatarSheet(false)}
                style={{
                  width: "100%", display: "flex", alignItems: "center", gap: 14,
                  padding: "14px 24px", background: "none", border: "none", cursor: "pointer",
                  borderBottom: "1px solid #F1E6E4",
                }}>
                <div style={{
                  width: 40, height: 40, borderRadius: "50%",
                  backgroundColor: "rgba(144,196,169,0.15)",
                  display: "flex", alignItems: "center", justifyContent: "center",
                }}>
                  <ImageIcon size={20} strokeWidth={2} style={{ color: "#90C4A9" }} />
                </div>
                <span style={{ fontSize: "16px", color: "#2B2B2B" }}>相册上传</span>
              </motion.button>
              {/* Cancel */}
              <motion.button whileTap={{ scale: 0.97 }} onClick={() => setShowAvatarSheet(false)}
                style={{
                  width: "100%", padding: "14px 24px", background: "none", border: "none", cursor: "pointer",
                }}>
                <span style={{ fontSize: "16px", color: "#8A8A8A" }}>取消</span>
              </motion.button>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Nickname Edit Page */}
      <AnimatePresence>
        {showNicknameEdit && (
          <NicknameEditPage
            currentName={nickname}
            onBack={() => setShowNicknameEdit(false)}
            onSave={(name) => { setNickname(name); setShowNicknameEdit(false); }}
          />
        )}
      </AnimatePresence>

      {/* Birthday Picker */}
      <AnimatePresence>
        {showBirthdayPicker && (
          <BirthdayPickerSheet
            currentDate={birthday}
            onClose={() => setShowBirthdayPicker(false)}
            onConfirm={(date) => { setBirthday(date); setShowBirthdayPicker(false); }}
          />
        )}
      </AnimatePresence>
    </motion.div>
  );
}

// ── Nickname Edit Page ──
function NicknameEditPage({ currentName, onBack, onSave }: {
  currentName: string; onBack: () => void; onSave: (name: string) => void;
}) {
  const [name, setName] = useState(currentName);
  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 220, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <div style={{
        display: "flex", alignItems: "center", justifyContent: "space-between",
        padding: "14px 16px", borderBottom: "1px solid #F1E6E4", backgroundColor: "#FFF6F4",
      }}>
        <button onClick={onBack} style={{ background: "none", border: "none", cursor: "pointer", padding: 0, display: "flex", alignItems: "center" }}>
          <ChevronLeft size={22} strokeWidth={2} style={{ color: "#2B2B2B" }} />
        </button>
        <span style={{ fontSize: "17px", fontWeight: 600, color: "#2B2B2B" }}>修改昵称</span>
        <motion.button whileTap={{ scale: 0.95 }} onClick={() => name.trim() && onSave(name.trim())}
          style={{ background: "none", border: "none", cursor: "pointer", padding: 0 }}>
          <span style={{ fontSize: "15px", fontWeight: 500, color: name.trim() && name.trim() !== currentName ? "#D77C8F" : "#CCCCCC" }}>保存</span>
        </motion.button>
      </div>
      <div style={{ padding: "24px 16px" }}>
        <div style={{
          backgroundColor: "#FFFFFF", borderRadius: 12, padding: "4px 16px",
          border: "1px solid #F1E6E4",
        }}>
          <input
            value={name}
            onChange={(e) => setName(e.target.value.slice(0, 20))}
            placeholder="请输入昵称"
            autoFocus
            style={{
              width: "100%", height: 48, border: "none", outline: "none",
              fontSize: "16px", color: "#2B2B2B", backgroundColor: "transparent",
              caretColor: "#F3CFCB",
            }}
          />
        </div>
        <p style={{ fontSize: "12px", color: "#8A8A8A", marginTop: 8, paddingLeft: 4 }}>
          {name.length}/20 个字符
        </p>
      </div>
    </motion.div>
  );
}

// ── Birthday Picker Sheet ──
function BirthdayPickerSheet({ currentDate, onClose, onConfirm }: {
  currentDate: string; onClose: () => void; onConfirm: (date: string) => void;
}) {
  const [selectedDate, setSelectedDate] = useState(currentDate);

  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      onClick={onClose}
      style={{ position: "fixed", inset: 0, zIndex: 300, backgroundColor: "rgba(0,0,0,0.35)", display: "flex", alignItems: "flex-end", justifyContent: "center" }}
    >
      <motion.div
        initial={{ y: "100%" }} animate={{ y: 0 }} exit={{ y: "100%" }}
        transition={{ type: "spring", damping: 28, stiffness: 300 }}
        onClick={(e) => e.stopPropagation()}
        style={{ width: "100%", maxWidth: 420, backgroundColor: "#FFFFFF", borderRadius: "16px 16px 0 0", paddingBottom: "max(24px, env(safe-area-inset-bottom))" }}
      >
        {/* Header */}
        <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "16px 20px", borderBottom: "1px solid #F1E6E4" }}>
          <button onClick={onClose} style={{ background: "none", border: "none", cursor: "pointer", fontSize: "15px", color: "#8A8A8A" }}>取消</button>
          <span style={{ fontSize: "16px", fontWeight: 600, color: "#2B2B2B" }}>选择生日</span>
          <motion.button whileTap={{ scale: 0.95 }} onClick={() => onConfirm(selectedDate)}
            style={{ background: "none", border: "none", cursor: "pointer", fontSize: "15px", fontWeight: 500, color: "#D77C8F" }}>确定</motion.button>
        </div>
        {/* Date input */}
        <div style={{ padding: "24px 20px", display: "flex", justifyContent: "center" }}>
          <input
            type="date"
            value={selectedDate}
            onChange={(e) => setSelectedDate(e.target.value)}
            max="2026-03-19"
            min="1920-01-01"
            style={{
              width: "100%", height: 52, borderRadius: 12,
              border: "1px solid #F1E6E4", backgroundColor: "#FFF6F4",
              padding: "0 16px", fontSize: "18px", color: "#2B2B2B",
              outline: "none", textAlign: "center",
              WebkitAppearance: "none",
            }}
          />
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── 用户协议 Sub-Page ──
function AgreementPage({ onBack }: { onBack: () => void }) {
  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 210, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title="用户协议" onBack={onBack} />
      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        <div style={{ backgroundColor: "#FFFFFF", borderRadius: 12, padding: "24px 20px" }}>
          <h2 style={{ fontSize: "17px", fontWeight: 600, color: "#2B2B2B", textAlign: "center", marginBottom: 20 }}>
            [平台名称]用户协议
          </h2>
          <div style={{ fontSize: "14px", color: "#4F4F4F", lineHeight: 1.8 }}>
            <p style={{ marginBottom: 16 }}>
              欢迎您使用[平台名称]（以下简称"本平台"）提供的各项服务。本用户协议（以下简称"本协议"）是您与[平台运营主体名称]（以下简称"本平台运营方"），统一社会信用代码：[具体代码]）之间就您注册、登录、使用本平台服务所订立的具有法律约束力的契约。
            </p>
            <p style={{ marginBottom: 16 }}>
              在您注册成为本平台用户或使用本平台任何服务前，请务必仔细阅读并充分理解本协议的全部条款，特别是关于本平台运营方免责条款、知识产权、用户隐私保护、争议解决方式以及限制或免除责任的条款（相关条款可能以加粗、下划线等形式提示您重点关注）。您一旦点击"同意""注册"或实际使用本平台服务，即表示您已充分阅读、理解并接受本协议的全部内容，自愿与本平台运营方订立本协议，并同意受本协议约束。若您不同意本协议任何条款，请勿注册或使用本平台服务。
            </p>
            <p style={{ marginBottom: 16 }}>
              本平台运营方有权根据法律法规变化、业务发展需要及技术升级等情况，对本协议内容进行修改或更新。修改后的协议内容将通过本平台首页公告、弹窗提示等合理方式向您公示。若您在本协议修改或更新后继续使用本平台服务，即视为您已充分阅读、理解并接受修改或更新后的协议内容；若您不同意修改或更新后的协议内容，请立即停止使用本平台服务。
            </p>
          </div>
        </div>
      </div>
    </motion.div>
  );
}

// ── 隐私政策 Sub-Page ──
function PrivacyPolicyPage({ onBack }: { onBack: () => void }) {
  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 210, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title="隐私政策" onBack={onBack} />
      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        <div style={{ backgroundColor: "#FFFFFF", borderRadius: 12, padding: "24px 20px" }}>
          <h2 style={{ fontSize: "17px", fontWeight: 600, color: "#2B2B2B", textAlign: "center", marginBottom: 20 }}>
            [平台名称]隐私政策
          </h2>
          <div style={{ fontSize: "14px", color: "#4F4F4F", lineHeight: 1.8 }}>
            <p style={{ marginBottom: 16 }}>
              欢迎您使用[平台运营主体名称]（以下简称"本平台"）提供的各项服务。[平台运营主体名称]（以下简称"我们"），统一社会信用代码：[具体代码]）作为本平台的运营方，高度重视您的个人信息保护与隐私安全。本隐私政策旨在向您清晰说明我们在收集、使用、存储、共享、转让、公开披露及保护您个人信息的具体做法，以及您享有的相关权利。
            </p>
            <p style={{ marginBottom: 16 }}>
              在您注册、登录或使用本平台任何服务前，请务必仔细阅读并充分理解本隐私政策的全部内容，特别是以加粗形式提示的与您重大利益相关的条款。您一旦点击"同意""注册"或实际使用本平台服务，即表示您已充分阅读、理解并接受本隐私政策的全部约定，同意我们按照本隐私政策处理您的个人信息。若您不同意本隐私政策的任何内容，请立即停止注册或使用本平台服务。
            </p>
            <p style={{ marginBottom: 16 }}>
              我们有权根据法律法规的更新、业务模式的调整及技术升级等情况，对本隐私政策进行修改或完善。修改后的隐私政策将通过本平台首页公告、弹窗提示等合理且足以引起您注意的方式向您公示。若您在本隐私政策修改后继续使用本平台服务，即视为您已充分阅读、理解并接受修改后的内容；若您不同意修改后的隐私政策，请立即停止使用本平台服务。
            </p>
            <h3 style={{ fontSize: "15px", fontWeight: 600, color: "#2B2B2B", marginBottom: 12, marginTop: 8 }}>
              一、政策概述
            </h3>
            <p style={{ fontSize: "14px", fontWeight: 500, color: "#2B2B2B", marginBottom: 8 }}>
              1.1 适用范围
            </p>
            <p style={{ marginBottom: 16 }}>
              本隐私政策适用于我们通过本平台（包括但不限于网站、移动应用程序、小程序等）向您提供的所有服务，以及在服务过程中对您个人信息的收集、使用、存储、共享、转让、公开披露等活动。
            </p>
            <p style={{ marginBottom: 16 }}>
              请注意，本平台可能包含指向第三方网站或服务的链接。这些第三方网站或服务有其独立的隐私政策，我们不对其隐私保护措施承担任何责任。建议您在访问任何第三方网站或使用其服务前，仔细阅读其隐私政策。
            </p>
          </div>
        </div>
      </div>
    </motion.div>
  );
}

// ── 设置 Sub-Page ──
function SettingsPage({ onBack, cooldownEnd, setCooldownEnd }: { onBack: () => void; cooldownEnd: number | null; setCooldownEnd: (v: number | null) => void }) {
  const [subView, setSubView] = useState<"none" | "agreement" | "privacy">("none");
  const [showCancelDialog, setShowCancelDialog] = useState(false);

  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 200, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title="设置" onBack={onBack} />
      
      {/* Cooldown banner */}
      <AnimatePresence>
        {cooldownEnd && (
          <motion.div initial={{ height: 0, opacity: 0 }} animate={{ height: "auto", opacity: 1 }} exit={{ height: 0, opacity: 0 }}
            style={{
              background: "linear-gradient(90deg, #E88D67 0%, #D97458 100%)",
              padding: "12px 16px", display: "flex", alignItems: "center", justifyContent: "space-between",
              overflow: "hidden",
            }}>
            <span style={{ fontSize: "13px", color: "#FFFFFF", fontWeight: 500 }}>
              注销冷静期倒计时：{cooldownEnd ? formatCooldown(cooldownEnd) : ""}
            </span>
            <motion.button whileTap={{ scale: 0.95 }} onClick={() => setCooldownEnd(null)}
              style={{
                height: 32, padding: "0 16px", borderRadius: 16, border: "1px solid rgba(255,255,255,0.6)",
                backgroundColor: "transparent", color: "#FFFFFF", fontSize: "13px", fontWeight: 500, cursor: "pointer",
              }}>撤回注销</motion.button>
          </motion.div>
        )}
      </AnimatePresence>

      <div style={{ padding: "16px", flex: 1 }}>
        <div style={{ backgroundColor: "#FFFFFF", borderRadius: 12, overflow: "hidden" }}>
          <RowItem label="注销账号" onClick={() => setShowCancelDialog(true)} />
          <RowItem label="用户协议" onClick={() => setSubView("agreement")} />
          <RowItem label="隐私政策" onClick={() => setSubView("privacy")} isLast />
        </div>
      </div>
      <AnimatePresence>
        {showCancelDialog && (
          <ConfirmDialog
            title="温馨提示"
            message="注销账号将清空所有数据，解绑手机号，有三天冷静期，冷静期结束后执行，三天内可撤回。"
            cancelText="注销"
            confirmText="再想想"
            onCancel={() => {
              setShowCancelDialog(false);
              setCooldownEnd(Date.now() + 3 * 24 * 3600 * 1000);
            }}
            onConfirm={() => setShowCancelDialog(false)}
          />
        )}
        {subView === "agreement" && <AgreementPage onBack={() => setSubView("none")} />}
        {subView === "privacy" && <PrivacyPolicyPage onBack={() => setSubView("none")} />}
      </AnimatePresence>
    </motion.div>
  );
}

// Helper function for cooldown formatting
function formatCooldown(cooldownEnd: number): string {
  const diff = cooldownEnd - Date.now();
  if (diff <= 0) return "00:00:00";
  const h = Math.floor(diff / 3600000);
  const m = Math.floor((diff % 3600000) / 60000);
  const s = Math.floor((diff % 60000) / 1000);
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

// ── 设备管理（魔镜） Sub-Page ──
interface MirrorDevice {
  id: string;
  name: string;
  battery: number;
  companionTime: number; // in hours
  brightness: number;
  colorTemp: number;
  volume: number;
  connected: boolean;
}

function DeviceManagePage({ onBack }: { onBack: () => void }) {
  const [devices, setDevices] = useState<MirrorDevice[]>([
    { id: "1", name: "卧室镜", battery: 85, companionTime: 128, brightness: 70, colorTemp: 50, volume: 60, connected: true },
    { id: "2", name: "新魔镜", battery: 60, companionTime: 45, brightness: 50, colorTemp: 40, volume: 50, connected: false },
  ]);
  const [currentDeviceId, setCurrentDeviceId] = useState("1");
  const [showDeviceList, setShowDeviceList] = useState(false);
  const [selectedDevice, setSelectedDevice] = useState<MirrorDevice | null>(null);
  const [editingDeviceId, setEditingDeviceId] = useState<string | null>(null);
  const [editName, setEditName] = useState("");
  const [showUnbindConfirm, setShowUnbindConfirm] = useState<string | null>(null);
  const [showAlreadyBound, setShowAlreadyBound] = useState(false);
  const [showContinueBind, setShowContinueBind] = useState(false);

  const currentDevice = devices.find(d => d.id === currentDeviceId) || devices[0];

  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 210, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      
      {/* Header */}
      <SubPageHeader title="魔镜" onBack={onBack} />

      <div style={{ flex: 1, padding: "16px", overflowY: "auto" }}>
        {/* Current Device Info Box */}
        <div style={{
          backgroundColor: "#FFFFFF", borderRadius: 16, padding: "18px",
          border: "1px solid #F1E6E4", marginBottom: 16,
          boxShadow: "0 2px 8px rgba(0,0,0,0.04)",
        }}>
          <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
            <div style={{
              width: 48, height: 48, borderRadius: "50%",
              background: "linear-gradient(135deg, #E8F4F8 0%, #F3CFCB 100%)",
              display: "flex", alignItems: "center", justifyContent: "center",
              border: "2px solid rgba(212,176,106,0.4)",
              flexShrink: 0,
            }}>
              <Sparkles size={24} style={{ color: "#D4B06A" }} />
            </div>
            
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 6, marginBottom: 2 }}>
                {editingDeviceId === currentDevice.id ? (
                  <input
                    value={editName}
                    onChange={(e) => setEditName(e.target.value)}
                    onBlur={() => {
                      if (editName.trim()) {
                        setDevices(prev => prev.map(dev => dev.id === currentDevice.id ? { ...dev, name: editName.trim() } : dev));
                      }
                      setEditingDeviceId(null);
                    }}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") {
                        if (editName.trim()) {
                          setDevices(prev => prev.map(dev => dev.id === currentDevice.id ? { ...dev, name: editName.trim() } : dev));
                        }
                        setEditingDeviceId(null);
                      }
                    }}
                    autoFocus
                    style={{
                      fontSize: "16px", fontWeight: 600, color: "#2B2B2B",
                      border: "1px solid #F3CFCB", borderRadius: 6, padding: "2px 6px",
                      outline: "none", flex: 1,
                    }}
                    onClick={(e) => e.stopPropagation()}
                  />
                ) : (
                  <span style={{ fontSize: "16px", fontWeight: 600, color: "#2B2B2B" }}>{currentDevice.name}</span>
                )}
                <motion.button whileTap={{ scale: 0.95 }}
                  onClick={(e) => {
                    e.stopPropagation();
                    setEditingDeviceId(currentDevice.id);
                    setEditName(currentDevice.name);
                  }}
                  style={{ background: "none", border: "none", cursor: "pointer", padding: 4, color: "#8A8A8A", display: "flex", alignItems: "center" }}>
                  <Edit2 size={14} />
                </motion.button>
              </div>
              <div style={{ fontSize: "12px", color: currentDevice.connected ? "#90C4A9" : "#8A8A8A", display: "flex", alignItems: "center", gap: 4 }}>
                <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: currentDevice.connected ? "#90C4A9" : "#8A8A8A" }} />
                {currentDevice.connected ? "已连接" : "未连接"}
              </div>
            </div>

            {/* View Details Button */}
            <motion.button whileTap={{ scale: 0.95 }} onClick={() => setSelectedDevice(currentDevice)}
              style={{
                height: 32, padding: "0 14px", borderRadius: 16, border: "none",
                background: "#F3CFCB", flexShrink: 0,
                fontSize: "13px", fontWeight: 500, color: "#2B2B2B", cursor: "pointer",
                boxShadow: "0 0 6px rgba(212,176,106,0.2), inset 0 0 0 1px rgba(212,176,106,0.15)",
              }}>查看详细设置</motion.button>
          </div>

          <div style={{ fontSize: "11px", color: "#8A8A8A", marginTop: 8, textAlign: "right" }}>当前使用</div>
        </div>

        {/* All Devices List */}
        <div style={{ marginBottom: 16 }}>
          <h3 style={{ fontSize: "15px", fontWeight: 600, color: "#2B2B2B", marginBottom: 12, paddingLeft: 4 }}>所有设备</h3>
          
          {devices.filter(d => d.id !== currentDeviceId).map((d) => (
            <div key={d.id} onClick={() => setSelectedDevice(d)}
              style={{
                backgroundColor: "#FFFFFF", borderRadius: 12, padding: "14px 16px", marginBottom: 10,
                border: "1px solid #F1E6E4", cursor: "pointer",
              }}>
              <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 10 }}>
                <div style={{
                  width: 40, height: 40, borderRadius: "50%",
                  background: "linear-gradient(135deg, #E8F4F8 0%, #F3CFCB 100%)",
                  display: "flex", alignItems: "center", justifyContent: "center",
                  border: "1.5px solid rgba(212,176,106,0.3)",
                }}>
                  <Sparkles size={18} style={{ color: "#D4B06A" }} />
                </div>
                <div style={{ flex: 1, display: "flex", alignItems: "center", gap: 8 }}>
                  {editingDeviceId === d.id ? (
                    <input
                      value={editName}
                      onChange={(e) => setEditName(e.target.value)}
                      onBlur={() => {
                        if (editName.trim()) {
                          setDevices(prev => prev.map(dev => dev.id === d.id ? { ...dev, name: editName.trim() } : dev));
                        }
                        setEditingDeviceId(null);
                      }}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") {
                          if (editName.trim()) {
                            setDevices(prev => prev.map(dev => dev.id === d.id ? { ...dev, name: editName.trim() } : dev));
                          }
                          setEditingDeviceId(null);
                        }
                      }}
                      autoFocus
                      style={{
                        fontSize: "15px", fontWeight: 500, color: "#2B2B2B",
                        border: "1px solid #F3CFCB", borderRadius: 6, padding: "4px 8px",
                        outline: "none", flex: 1,
                      }}
                      onClick={(e) => e.stopPropagation()}
                    />
                  ) : (
                    <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B", flex: 1 }}>{d.name}</span>
                  )}
                  <motion.button whileTap={{ scale: 0.95 }}
                    onClick={(e) => {
                      e.stopPropagation();
                      setEditingDeviceId(d.id);
                      setEditName(d.name);
                    }}
                    style={{ background: "none", border: "none", cursor: "pointer", padding: 4, color: "#8A8A8A" }}>
                    <Edit2 size={14} />
                  </motion.button>
                </div>
              </div>
              
              <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
                <div style={{ fontSize: "12px", color: d.connected ? "#90C4A9" : "#8A8A8A", display: "flex", alignItems: "center", gap: 4 }}>
                  <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: d.connected ? "#90C4A9" : "#8A8A8A" }} />
                  {d.connected ? "已连接" : "未连接"}
                </div>
                {!d.connected && (
                  <motion.button whileTap={{ scale: 0.95 }}
                    onClick={(e) => {
                      e.stopPropagation();
                      setDevices(prev => prev.map(dev => ({
                        ...dev,
                        connected: dev.id === d.id ? true : (dev.id === currentDeviceId ? false : dev.connected)
                      })));
                      setCurrentDeviceId(d.id);
                    }}
                    style={{
                      height: 28, padding: "0 14px", borderRadius: 14,
                      border: "1px solid #F3CFCB", backgroundColor: "#FFF6F4",
                      fontSize: "12px", fontWeight: 500, color: "#C4917E", cursor: "pointer",
                    }}>连接</motion.button>
                )}
              </div>
            </div>
          ))}
        </div>

        {/* Add device button */}
        <motion.button whileTap={{ scale: 0.95 }} onClick={() => setShowContinueBind(true)}
          style={{
            width: "100%", height: 48, borderRadius: 24, border: "none",
            background: "#F3CFCB",
            fontSize: "16px", fontWeight: 500, color: "#2B2B2B", cursor: "pointer",
            boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
          }}>添加设备</motion.button>
      </div>

      {/* Device List Dialog - REMOVED */}
      <AnimatePresence>
        {false && showDeviceList && (
          <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
            className="fixed inset-0 flex items-center justify-center z-[220]"
            style={{ backgroundColor: "rgba(0,0,0,0.4)" }}
            onClick={() => setShowDeviceList(false)}>
            <motion.div initial={{ scale: 0.9, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.9, opacity: 0 }}
              transition={{ type: "spring", damping: 22, stiffness: 200 }}
              className="mx-5 w-full max-w-sm"
              onClick={(e) => e.stopPropagation()}
              style={{
                backgroundColor: "#FFFFFF", borderRadius: 20,
                padding: "24px 20px", maxHeight: "70vh", overflowY: "auto",
                boxShadow: "0 20px 60px rgba(0,0,0,0.15)",
              }}>
              <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 20 }}>
                <h3 style={{ fontSize: "18px", fontWeight: 600, color: "#2B2B2B", fontFamily: "'Noto Serif SC', serif" }}>设备列表</h3>
                <motion.button whileTap={{ scale: 0.95 }} onClick={() => setShowDeviceList(false)}
                  style={{ background: "none", border: "none", cursor: "pointer", padding: 4, color: "#8A8A8A" }}>
                  <X size={20} />
                </motion.button>
              </div>

              {devices.map((d) => (
                <div key={d.id} onClick={() => { setSelectedDevice(d); setShowDeviceList(false); }}
                  style={{
                    backgroundColor: "#FFFFFF", borderRadius: 12, padding: "14px 16px", marginBottom: 10,
                    border: "1px solid #F1E6E4", cursor: "pointer", position: "relative",
                  }}>
                  <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 10 }}>
                    <div style={{
                      width: 40, height: 40, borderRadius: "50%",
                      background: "linear-gradient(135deg, #E8F4F8 0%, #F3CFCB 100%)",
                      display: "flex", alignItems: "center", justifyContent: "center",
                      border: "1.5px solid rgba(212,176,106,0.3)",
                    }}>
                      <Sparkles size={18} style={{ color: "#D4B06A" }} />
                    </div>
                    <div style={{ flex: 1, display: "flex", alignItems: "center", gap: 8 }}>
                      {editingDeviceId === d.id ? (
                        <input
                          value={editName}
                          onChange={(e) => setEditName(e.target.value)}
                          onBlur={() => {
                            if (editName.trim()) {
                              setDevices(prev => prev.map(dev => dev.id === d.id ? { ...dev, name: editName.trim() } : dev));
                            }
                            setEditingDeviceId(null);
                          }}
                          onKeyDown={(e) => {
                            if (e.key === "Enter") {
                              if (editName.trim()) {
                                setDevices(prev => prev.map(dev => dev.id === d.id ? { ...dev, name: editName.trim() } : dev));
                              }
                              setEditingDeviceId(null);
                            }
                          }}
                          autoFocus
                          style={{
                            fontSize: "15px", fontWeight: 500, color: "#2B2B2B",
                            border: "1px solid #F3CFCB", borderRadius: 6, padding: "4px 8px",
                            outline: "none", flex: 1,
                          }}
                          onClick={(e) => e.stopPropagation()}
                        />
                      ) : (
                        <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B", flex: 1 }}>{d.name}</span>
                      )}
                      <motion.button whileTap={{ scale: 0.95 }}
                        onClick={(e) => {
                          e.stopPropagation();
                          setEditingDeviceId(d.id);
                          setEditName(d.name);
                        }}
                        style={{ background: "none", border: "none", cursor: "pointer", padding: 4, color: "#8A8A8A" }}>
                        <Edit2 size={14} />
                      </motion.button>
                    </div>
                  </div>
                  
                  <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
                    <div style={{ fontSize: "12px", color: d.connected ? "#90C4A9" : "#8A8A8A", display: "flex", alignItems: "center", gap: 4 }}>
                      <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: d.connected ? "#90C4A9" : "#8A8A8A" }} />
                      {d.connected ? "已连接" : "未连接"}
                    </div>
                    {!d.connected && (
                      <motion.button whileTap={{ scale: 0.95 }}
                        onClick={(e) => {
                          e.stopPropagation();
                          setDevices(prev => prev.map(dev => ({
                            ...dev,
                            connected: dev.id === d.id ? true : (dev.id === currentDeviceId ? false : dev.connected)
                          })));
                          setCurrentDeviceId(d.id);
                        }}
                        style={{
                          height: 28, padding: "0 14px", borderRadius: 14,
                          border: "1px solid #F3CFCB", backgroundColor: "#FFF6F4",
                          fontSize: "12px", fontWeight: 500, color: "#C4917E", cursor: "pointer",
                        }}>连接</motion.button>
                    )}
                  </div>
                </div>
              ))}
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Device Detail Page */}
      <AnimatePresence>
        {selectedDevice && (
          <DeviceDetailPage
            device={selectedDevice}
            onBack={() => setSelectedDevice(null)}
            onUpdate={(updated) => {
              setDevices(prev => prev.map(d => d.id === updated.id ? updated : d));
              setSelectedDevice(updated);
            }}
            onUnbind={() => {
              setShowUnbindConfirm(selectedDevice.id);
            }}
          />
        )}
      </AnimatePresence>

      {/* Unbind confirm */}
      <AnimatePresence>
        {showUnbindConfirm && (
          <ConfirmDialog
            title="温馨提示"
            message="您确定要与该设备解除绑定？解绑设备后，该设备将无法访问当前账户 id 信息。"
            cancelText="取消"
            confirmText="确定"
            confirmDanger
            onCancel={() => setShowUnbindConfirm(null)}
            onConfirm={() => {
              setDevices(prev => prev.filter(d => d.id !== showUnbindConfirm));
              setShowUnbindConfirm(null);
            }}
          />
        )}
      </AnimatePresence>

      {/* Already bound error */}
      <AnimatePresence>
        {showAlreadyBound && (
          <ErrorDialog message="该设备已被绑定&#10;请解除绑定或更换设备" onClose={() => setShowAlreadyBound(false)} />
        )}
      </AnimatePresence>

      {/* Continue binding dialog */}
      <AnimatePresence>
        {showContinueBind && (
          <ConfirmDialog
            title="温馨提示"
            message="检测到上次未完成绑定后退出，是否继续绑定。"
            cancelText="取消"
            confirmText="继续"
            onCancel={() => setShowContinueBind(false)}
            onConfirm={() => {
              setShowContinueBind(false);
              // Simulate adding a device
              setDevices(prev => [...prev, { id: String(Date.now()), name: "新魔镜" }]);
            }}
          />
        )}
      </AnimatePresence>
    </motion.div>
  );
}

// ── Device Detail Page ──
function DeviceDetailPage({ device, onBack, onUpdate, onUnbind }: {
  device: MirrorDevice;
  onBack: () => void;
  onUpdate: (device: MirrorDevice) => void;
  onUnbind: () => void;
}) {
  const [brightness, setBrightness] = useState(device.brightness);
  const [colorTemp, setColorTemp] = useState(device.colorTemp);
  const [volume, setVolume] = useState(device.volume);
  const [showWifiConfig, setShowWifiConfig] = useState(false);

  const handleSave = () => {
    onUpdate({ ...device, brightness, colorTemp, volume });
  };

  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 220, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title={device.name} onBack={onBack} />

      <div style={{ flex: 1, padding: "16px", overflowY: "auto" }}>
        {/* Device Icon & Status */}
        <div style={{
          display: "flex", alignItems: "center", justifyContent: "center",
          marginBottom: 24, paddingTop: 8,
        }}>
          <div style={{
            width: 80, height: 80, borderRadius: "50%",
            background: "linear-gradient(135deg, #E8F4F8 0%, #F3CFCB 100%)",
            display: "flex", alignItems: "center", justifyContent: "center",
            border: "3px solid rgba(212,176,106,0.4)",
            boxShadow: "0 4px 16px rgba(212,176,106,0.2)",
          }}>
            <Sparkles size={36} style={{ color: "#D4B06A" }} />
          </div>
        </div>

        {/* Stats Cards */}
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12, marginBottom: 24 }}>
          <div style={{
            backgroundColor: "#FFFFFF", borderRadius: 12, padding: "16px",
            border: "1px solid #F1E6E4", textAlign: "center",
          }}>
            <Battery size={20} style={{ color: "#90C4A9", marginBottom: 8 }} />
            <div style={{ fontSize: "24px", fontWeight: 600, color: "#2B2B2B", marginBottom: 4 }}>{device.battery}%</div>
            <div style={{ fontSize: "12px", color: "#8A8A8A" }}>电量</div>
          </div>
          <div style={{
            backgroundColor: "#FFFFFF", borderRadius: 12, padding: "16px",
            border: "1px solid #F1E6E4", textAlign: "center",
          }}>
            <Clock size={20} style={{ color: "#D4B06A", marginBottom: 8 }} />
            <div style={{ fontSize: "24px", fontWeight: 600, color: "#2B2B2B", marginBottom: 4 }}>{device.companionTime}h</div>
            <div style={{ fontSize: "12px", color: "#8A8A8A" }}>陪伴时长</div>
          </div>
        </div>

        {/* Settings */}
        <div style={{
          backgroundColor: "#FFFFFF", borderRadius: 16, padding: "20px",
          border: "1px solid #F1E6E4", marginBottom: 16,
        }}>
          {/* Brightness */}
          <div style={{ marginBottom: 24 }}>
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 12 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <Sun size={18} style={{ color: "#D4B06A" }} />
                <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B" }}>亮度</span>
              </div>
              <span style={{ fontSize: "14px", fontWeight: 600, color: "#C4917E" }}>{brightness}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={brightness}
              onChange={(e) => setBrightness(Number(e.target.value))}
              style={{
                width: "100%", height: 6, borderRadius: 3,
                background: `linear-gradient(to right, #F3CFCB 0%, #F3CFCB ${brightness}%, #EEEEEE ${brightness}%, #EEEEEE 100%)`,
                outline: "none", appearance: "none", cursor: "pointer",
              }}
            />
          </div>

          {/* Color Temperature */}
          <div style={{ marginBottom: 24 }}>
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 12 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <Sun size={18} style={{ color: "#D4B06A" }} />
                <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B" }}>色温</span>
              </div>
              <span style={{ fontSize: "14px", fontWeight: 600, color: "#C4917E" }}>{colorTemp}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={colorTemp}
              onChange={(e) => setColorTemp(Number(e.target.value))}
              style={{
                width: "100%", height: 6, borderRadius: 3,
                background: `linear-gradient(to right, #F3CFCB 0%, #F3CFCB ${colorTemp}%, #EEEEEE ${colorTemp}%, #EEEEEE 100%)`,
                outline: "none", appearance: "none", cursor: "pointer",
              }}
            />
          </div>

          {/* Volume */}
          <div style={{ marginBottom: 0 }}>
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 12 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <Volume2 size={18} style={{ color: "#7CBFD4" }} />
                <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B" }}>声音</span>
              </div>
              <span style={{ fontSize: "14px", fontWeight: 600, color: "#C4917E" }}>{volume}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={volume}
              onChange={(e) => setVolume(Number(e.target.value))}
              style={{
                width: "100%", height: 6, borderRadius: 3,
                background: `linear-gradient(to right, #7CBFD4 0%, #7CBFD4 ${volume}%, #EEEEEE ${volume}%, #EEEEEE 100%)`,
                outline: "none", appearance: "none", cursor: "pointer",
              }}
            />
          </div>
        </div>

        {/* Action Buttons */}
        <div style={{
          backgroundColor: "#FFFFFF", borderRadius: 16, padding: "16px",
          border: "1px solid #F1E6E4", marginBottom: 16,
        }}>
          <motion.button whileTap={{ scale: 0.95 }}
            onClick={() => setShowWifiConfig(true)}
            style={{
              width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
              padding: "14px 0", background: "none", border: "none", cursor: "pointer",
            }}>
            <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
              <Wifi size={20} style={{ color: "#90C4A9" }} />
              <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B" }}>更换WiFi</span>
            </div>
            <ChevronRight size={18} style={{ color: "#8A8A8A" }} />
          </motion.button>
        </div>

        {/* Save Button */}
        <motion.button whileTap={{ scale: 0.95 }} onClick={handleSave}
          style={{
            width: "100%", height: 48, borderRadius: 24, border: "none",
            background: "#F3CFCB", marginBottom: 12,
            fontSize: "16px", fontWeight: 500, color: "#2B2B2B", cursor: "pointer",
            boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
          }}>保存设置</motion.button>

        {/* Unbind Button */}
        <motion.button whileTap={{ scale: 0.95 }} onClick={() => { onBack(); onUnbind(); }}
          style={{
            width: "100%", height: 44, borderRadius: 22, border: "1px solid #F3CFCB",
            background: "#FFFFFF",
            fontSize: "15px", fontWeight: 500, color: "#D77C8F", cursor: "pointer",
          }}>解除绑定</motion.button>
      </div>

      {/* WiFi Config Sub-Page */}
      <AnimatePresence>
        {showWifiConfig && (
          <WiFiConfigPage onBack={() => setShowWifiConfig(false)} />
        )}
      </AnimatePresence>
    </motion.div>
  );
}

// ── WiFi Config Page ──
function WiFiConfigPage({ onBack }: { onBack: () => void }) {
  const [selectedWifi, setSelectedWifi] = useState("");
  const [password, setPassword] = useState("");
  const [showDropdown, setShowDropdown] = useState(false);
  const [showSavedWifi, setShowSavedWifi] = useState(false);
  const [connecting, setConnecting] = useState(false);

  const availableNetworks = ["Home_WiFi_5G", "Office_Network", "Guest_WiFi"];
  const savedNetworks = [{ ssid: "Home_WiFi_5G", password: "saved" }, { ssid: "Office_Network", password: "saved" }];

  const handleConnect = () => {
    if (!selectedWifi || !password) return;
    setConnecting(true);
    setTimeout(() => {
      setConnecting(false);
      onBack();
    }, 2000);
  };

  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 230, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title="WiFi配网" onBack={onBack} />

      <div style={{ flex: 1, padding: "20px 16px", overflowY: "auto" }}>
        {/* Title */}
        <div style={{ textAlign: "center", marginBottom: 24 }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: 6, marginBottom: 8 }}>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
            <h2 style={{ fontSize: "18px", fontWeight: 600, color: "#2B2B2B", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.05em" }}>为魔镜编织连接这个世界的网络</h2>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
          </div>
        </div>

        {/* WiFi Selection */}
        <div style={{ marginBottom: 20 }}>
          <label style={{ fontSize: "13px", fontWeight: 500, color: "#4F4F4F", marginBottom: 6, display: "block" }}>WiFi名称：</label>
          <div style={{ position: "relative" }}>
            <button
              onClick={() => setShowDropdown(!showDropdown)}
              style={{
                width: "100%", height: 48, borderRadius: 12, border: "0.75px solid #F1E6E4",
                backgroundColor: "#FFF6F4", padding: "0 16px", textAlign: "left",
                fontSize: "15px", color: selectedWifi ? "#2B2B2B" : "#8A8A8A", cursor: "pointer",
                display: "flex", alignItems: "center", justifyContent: "space-between",
              }}>
              <span>{selectedWifi || "请选择一个WiFi网络"}</span>
              <ChevronDown size={18} style={{ color: "#8A8A8A" }} />
            </button>

            {showDropdown && (
              <div style={{
                position: "absolute", top: "calc(100% + 4px)", left: 0, right: 0,
                backgroundColor: "#FFFFFF", borderRadius: 12, border: "1px solid #F1E6E4",
                boxShadow: "0 4px 12px rgba(0,0,0,0.1)", zIndex: 10, maxHeight: 200, overflowY: "auto",
              }}>
                {availableNetworks.map((network) => (
                  <button key={network}
                    onClick={() => { setSelectedWifi(network); setShowDropdown(false); }}
                    style={{
                      width: "100%", padding: "12px 16px", border: "none", backgroundColor: "transparent",
                      textAlign: "left", fontSize: "15px", color: "#2B2B2B", cursor: "pointer",
                      borderBottom: "1px solid #F1E6E4",
                    }}>
                    {network}
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Password Input */}
        <div style={{ marginBottom: 20 }}>
          <label style={{ fontSize: "13px", fontWeight: 500, color: "#4F4F4F", marginBottom: 6, display: "block" }}>WiFi密码：</label>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="请输入WiFi密码"
            style={{
              width: "100%", height: 48, borderRadius: 12, border: "0.75px solid #F1E6E4",
              backgroundColor: "#FFF6F4", padding: "0 16px",
              fontSize: "15px", color: "#2B2B2B", outline: "none",
            }}
          />
        </div>

        {/* Connect Button */}
        <motion.button whileTap={{ scale: 0.95 }}
          onClick={handleConnect}
          disabled={connecting || !selectedWifi || !password}
          style={{
            width: "100%", height: 44, borderRadius: 8, border: "none",
            background: (selectedWifi && password && !connecting) ? "#F3CFCB" : "#EEEEEE",
            fontSize: "15px", fontWeight: 500,
            color: (selectedWifi && password && !connecting) ? "#2B2B2B" : "#999999",
            cursor: (selectedWifi && password && !connecting) ? "pointer" : "default",
            boxShadow: (selectedWifi && password && !connecting) ? "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)" : "none",
            marginBottom: 14,
          }}>{connecting ? "魔法连接中..." : "建立魔法连接"}</motion.button>

        {/* Saved WiFi */}
        <button
          onClick={() => setShowSavedWifi(!showSavedWifi)}
          style={{
            width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
            padding: "10px 0", background: "none", border: "none", cursor: "pointer",
            borderTop: "1px solid #F1E6E4",
          }}>
          <span style={{ fontSize: "14px", fontWeight: 500, color: "#666666" }}>已保存的WiFi</span>
          <ChevronRight size={16} style={{ color: "#8A8A8A", transform: showSavedWifi ? "rotate(90deg)" : "none", transition: "transform 0.2s" }} />
        </button>

        {showSavedWifi && (
          <div style={{ marginTop: 12 }}>
            {savedNetworks.map((network) => (
              <motion.button key={network.ssid} whileTap={{ scale: 0.98 }}
                onClick={() => { setSelectedWifi(network.ssid); setPassword(""); }}
                style={{
                  width: "100%", padding: "12px 16px", marginBottom: 8,
                  backgroundColor: "#FFFFFF", borderRadius: 12, border: "1px solid #F1E6E4",
                  textAlign: "left", cursor: "pointer", display: "flex", alignItems: "center", gap: 10,
                }}>
                <Wifi size={16} style={{ color: "#90C4A9" }} />
                <span style={{ fontSize: "14px", color: "#2B2B2B" }}>{network.ssid}</span>
              </motion.button>
            ))}
          </div>
        )}
      </div>
    </motion.div>
  );
}

// ── 修改名称 Sub-Page ──
function RenameDevicePage({ device, onBack, onSave }: {
  device: MirrorDevice; onBack: () => void; onSave: (name: string) => void;
}) {
  const [name, setName] = useState("");

  return (
    <motion.div initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }} transition={{ type: "tween", duration: 0.25 }}
      style={{ position: "absolute", inset: 0, zIndex: 220, backgroundColor: "#FFF6F4", display: "flex", flexDirection: "column" }}>
      <SubPageHeader title="修改名称" onBack={onBack} />
      <div style={{ padding: "24px 16px" }}>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="输入新名称"
          style={{
            width: "100%", height: 48, borderRadius: 24, border: "none",
            backgroundColor: "#FFFFFF", padding: "0 20px",
            fontSize: "15px", color: "#2B2B2B", outline: "none",
            boxSizing: "border-box",
          }}
        />
        <motion.button
          whileTap={{ scale: 0.95 }}
          onClick={() => name.trim() && onSave(name.trim())}
          style={{
            width: "100%", height: 48, borderRadius: 24, border: "none",
            background: name.trim() ? "#F3CFCB" : "#EEEEEE",
            fontSize: "16px", fontWeight: 500,
            color: name.trim() ? "#2B2B2B" : "#999999",
            cursor: name.trim() ? "pointer" : "default",
            boxShadow: name.trim() ? "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)" : "none",
            marginTop: 16,
          }}
        >确定</motion.button>
      </div>
    </motion.div>
  );
}

// ── Main ProfilePage ──
type ProfileView = "main" | "profile-detail" | "settings" | "device";

export function ProfilePage({ onNavigateAway, onNavigateHome }: { onNavigateAway?: () => void; onNavigateHome?: () => void } = {}) {
  const [notifications, setNotifications] = useState(true);
  const [currentView, setCurrentView] = useState<ProfileView>("main");
  const [cooldownEnd, setCooldownEnd] = useState<number | null>(null);
  const [mainRemaining, setMainRemaining] = useState("");
  const [showLogoutConfirm, setShowLogoutConfirm] = useState(false);
  const [isLoggedIn, setIsLoggedIn] = useState(true);

  useEffect(() => {
    if (currentView === "main") {
      onNavigateHome?.();
    } else {
      onNavigateAway?.();
    }
  }, [currentView]);

  useEffect(() => {
    if (!cooldownEnd) { setMainRemaining(""); return; }
    const tick = () => {
      const diff = cooldownEnd - Date.now();
      if (diff <= 0) { setCooldownEnd(null); setMainRemaining(""); return; }
      const h = Math.floor(diff / 3600000);
      const m = Math.floor((diff % 3600000) / 60000);
      const s = Math.floor((diff % 60000) / 1000);
      setMainRemaining(`${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`);
    };
    tick();
    const id = setInterval(tick, 1000);
    return () => clearInterval(id);
  }, [cooldownEnd]);

  const menuItems = [
    { icon: Smartphone, label: "设备管理", subtitle: "魔镜连接状态", color: "#90C4A9", action: () => setCurrentView("device") },
    { icon: Bell, label: "消息通知", subtitle: notifications ? "已开启" : "已关闭", color: "#D4B06A", hasToggle: true },
    { icon: Settings, label: "设置", subtitle: "用户协议、隐私政策", color: "#8A8A8A", action: () => setCurrentView("settings") },
  ];

  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#FFF6F4", position: "relative" }}>
      {/* ── Page Corner Line Decorations ── */}
      <div style={{ position: "absolute", top: 8, left: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 8, right: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, left: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, right: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      {/* ── Gold Sparkle Stars ── */}
      <motion.div style={{ position: "absolute", top: 50, right: 18, zIndex: 50, pointerEvents: "none" }} animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.85, 1.15, 0.85] }} transition={{ duration: 3.5, repeat: Infinity, ease: "easeInOut" }}>
        <Sparkles size={10} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div style={{ position: "absolute", top: 200, left: 14, zIndex: 50, pointerEvents: "none" }} animate={{ opacity: [0.15, 0.55, 0.15], scale: [0.9, 1.1, 0.9] }} transition={{ duration: 4, delay: 1, repeat: Infinity, ease: "easeInOut" }}>
        <Sparkles size={8} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div style={{ position: "absolute", bottom: 150, right: 22, zIndex: 50, pointerEvents: "none" }} animate={{ opacity: [0.2, 0.6, 0.2], scale: [0.8, 1.12, 0.8] }} transition={{ duration: 3, delay: 0.5, repeat: Infinity, ease: "easeInOut" }}>
        <Sparkles size={9} style={{ color: "#D4B06A" }} />
      </motion.div>

      {/* Magical background sparkles */}
      <div className="absolute inset-0 pointer-events-none overflow-hidden" style={{ zIndex: 0 }}>
        {[...Array(8)].map((_, i) => (
          <div key={i} style={{
            position: "absolute",
            left: `${15 + (i * 12) % 80}%`,
            top: `${10 + (i * 17) % 70}%`,
            width: 3 + (i % 3),
            height: 3 + (i % 3),
            borderRadius: "50%",
            background: "radial-gradient(circle, rgba(212,176,106,0.5) 0%, transparent 70%)",
            boxShadow: `0 0 ${4 + i * 2}px rgba(212,176,106,0.3)`,
            animation: `pulse ${3 + i * 0.5}s ease-in-out infinite alternate`,
          }} />
        ))}
      </div>

      {/* Header */}
      <div
        className="px-5 pt-8 pb-6 relative"
        style={{
          background: "linear-gradient(180deg, #FFF0ED 0%, #FFF7F5 50%, #FFF6F4 100%)",
          borderBottom: "1px solid #F1E6E4",
        }}
      >
        <div style={{ position: "absolute", top: 0, left: "10%", right: "10%", height: "1px", background: "linear-gradient(90deg, transparent, rgba(212,176,106,0.3), transparent)" }} />
        <h1 style={{ fontSize: "24px", fontWeight: 600, color: "#6B4F3F", marginBottom: "4px", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.04em" }}>
          精灵服务
        </h1>
        <p style={{ fontSize: "14px", color: "#8A8A8A" }}>管理你的魔镜账户与设置</p>
      </div>

      {/* Cooldown banner on main page */}
      <AnimatePresence>
        {cooldownEnd && mainRemaining && (
          <motion.div
            initial={{ height: 0, opacity: 0 }} animate={{ height: "auto", opacity: 1 }} exit={{ height: 0, opacity: 0 }}
            style={{
              background: "linear-gradient(90deg, #E88D67 0%, #D97458 100%)",
              padding: "12px 16px", display: "flex", alignItems: "center", justifyContent: "space-between",
              overflow: "hidden", position: "relative", zIndex: 10,
            }}>
            <span style={{ fontSize: "13px", color: "#FFFFFF", fontWeight: 500 }}>
              注销冷静期倒计时：{mainRemaining}
            </span>
            <motion.button whileTap={{ scale: 0.95 }} onClick={() => setCooldownEnd(null)}
              style={{
                height: 32, padding: "0 16px", borderRadius: 16, border: "1px solid rgba(255,255,255,0.6)",
                backgroundColor: "transparent", color: "#FFFFFF", fontSize: "13px", fontWeight: 500, cursor: "pointer",
                flexShrink: 0,
              }}>撤回注销</motion.button>
          </motion.div>
        )}
      </AnimatePresence>

      {/* User Profile Card — click opens 个人档案 */}
      <div className="px-4 py-4">
        <motion.div
          whileTap={{ scale: 0.98 }}
          onClick={() => isLoggedIn ? setCurrentView("profile-detail") : setIsLoggedIn(true)}
          style={{
            backgroundColor: "#FFFFFF",
            borderRadius: "16px",
            padding: "20px",
            border: "1px solid rgba(212,176,106,0.3)",
            display: "flex",
            alignItems: "center",
            gap: "16px",
            cursor: "pointer",
            position: "relative",
            overflow: "hidden",
          }}
        >
          {/* Corner decorations */}
          <div style={{ position: "absolute", top: 8, left: 8, width: 20, height: 20, borderTop: "1.5px solid rgba(212,176,106,0.4)", borderLeft: "1.5px solid rgba(212,176,106,0.4)", pointerEvents: "none", zIndex: 1 }} />
          <div style={{ position: "absolute", top: 8, right: 8, width: 20, height: 20, borderTop: "1.5px solid rgba(212,176,106,0.4)", borderRight: "1.5px solid rgba(212,176,106,0.4)", pointerEvents: "none", zIndex: 1 }} />
          <div style={{ position: "absolute", bottom: 8, left: 8, width: 20, height: 20, borderBottom: "1.5px solid rgba(212,176,106,0.4)", borderLeft: "1.5px solid rgba(212,176,106,0.4)", pointerEvents: "none", zIndex: 1 }} />
          <div style={{ position: "absolute", bottom: 8, right: 8, width: 20, height: 20, borderBottom: "1.5px solid rgba(212,176,106,0.4)", borderRight: "1.5px solid rgba(212,176,106,0.4)", pointerEvents: "none", zIndex: 1 }} />
          <Sparkles size={10} style={{ position: "absolute", top: 10, right: 14, color: "#D4B06A", opacity: 0.45, zIndex: 1 }} />
          <Sparkles size={8} style={{ position: "absolute", bottom: 10, left: 14, color: "#D4B06A", opacity: 0.3, zIndex: 1 }} />
          <div style={{
            width: 64, height: 64, borderRadius: "50%",
            overflow: "hidden",
            border: "2px solid #F3CFCB",
            boxShadow: "0 4px 12px rgba(243,207,203,0.3)",
            flexShrink: 0,
            display: "flex", alignItems: "center", justifyContent: "center",
            backgroundColor: isLoggedIn ? "transparent" : "#F8F0EE",
          }}>
            {isLoggedIn ? (
              <img src={fairyImg} alt="avatar" style={{ width: "100%", height: "100%", objectFit: "cover" }} />
            ) : (
              <User size={28} style={{ color: "#CCBBBB" }} />
            )}
          </div>
          <div className="flex-1">
            {isLoggedIn ? (
              <>
                <h3 style={{ fontSize: "18px", fontWeight: 500, color: "#2B2B2B", marginBottom: "4px" }}>
                  Alisa
                </h3>
                <p style={{ fontSize: "13px", color: "#8A8A8A" }}>冒泡的鱼儿 · ID: 203847</p>
              </>
            ) : (
              <h3 style={{ fontSize: "18px", fontWeight: 500, color: "#8A8A8A" }}>
                点击登录
              </h3>
            )}
          </div>
          <ChevronRight size={20} style={{ color: "#8A8A8A" }} />
        </motion.div>
      </div>

      {/* Menu Items */}
      <div className="flex-1 overflow-y-auto no-scrollbar px-4 pb-24">
        <div className="space-y-2">
          {menuItems.map((item, index) => (
            <motion.button
              key={index}
              whileTap={{ scale: 0.98 }}
              onClick={item.action}
              style={{
                width: "100%",
                backgroundColor: "#FFFFFF",
                border: "1px solid #F1E6E4",
                borderRadius: "12px",
                padding: "16px",
                display: "flex",
                alignItems: "center",
                gap: "12px",
                cursor: "pointer",
                textAlign: "left",
              }}
            >
              <div style={{
                width: 40, height: 40, borderRadius: "10px",
                backgroundColor: `${item.color}15`,
                display: "flex", alignItems: "center", justifyContent: "center",
                flexShrink: 0,
              }}>
                <item.icon size={20} style={{ color: item.color }} strokeWidth={2} />
              </div>
              <div className="flex-1 min-w-0">
                <h4 style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B", marginBottom: "2px" }}>
                  {item.label}
                </h4>
                <p style={{ fontSize: "13px", color: "#8A8A8A" }}>{item.subtitle}</p>
              </div>
              {item.hasToggle ? (
                <div
                  onClick={(e) => { e.stopPropagation(); setNotifications(!notifications); }}
                  style={{
                    width: 44, height: 24, borderRadius: "12px",
                    backgroundColor: notifications ? "#90C4A9" : "#E0E0E0",
                    position: "relative", transition: "background-color 0.2s", cursor: "pointer",
                  }}
                >
                  <div style={{
                    position: "absolute", top: "2px",
                    left: notifications ? "22px" : "2px",
                    width: "20px", height: "20px", borderRadius: "50%",
                    backgroundColor: "#FFFFFF", transition: "left 0.2s",
                    boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                  }} />
                </div>
              ) : (
                <ChevronRight size={18} style={{ color: "#8A8A8A" }} />
              )}
            </motion.button>
          ))}
        </div>

        {/* Logout Button */}
        <motion.button
          whileTap={{ scale: 0.98 }}
          onClick={() => setShowLogoutConfirm(true)}
          style={{
            width: "100%", backgroundColor: "#FFFFFF",
            border: "1px solid #F1E6E4", borderRadius: "12px",
            padding: "16px", display: "flex", alignItems: "center",
            justifyContent: "center", gap: "8px", cursor: "pointer", marginTop: "16px",
          }}
        >
          <LogOut size={18} style={{ color: "#F5A6A6" }} strokeWidth={2} />
          <span style={{ fontSize: "15px", fontWeight: 500, color: "#F5A6A6" }}>退出登录</span>
        </motion.button>

        {/* Footer */}
        <div className="text-center mt-6 mb-4">
          <p style={{ fontSize: "12px", color: "#8A8A8A", lineHeight: "1.6" }}>
            魔镜肌肤秘典 · 专业护肤智能助手
          </p>
          <p style={{ fontSize: "11px", color: "#BBBBBB", marginTop: "4px" }}>
            © 2026 MagicMirror. All rights reserved.
          </p>
        </div>
      </div>

      {/* ── Sub-views ── */}
      <AnimatePresence>
        {currentView === "profile-detail" && (
          <ProfileDetailPage onBack={() => setCurrentView("main")} />
        )}
        {currentView === "settings" && (
          <SettingsPage onBack={() => setCurrentView("main")} cooldownEnd={cooldownEnd} setCooldownEnd={setCooldownEnd} />
        )}
        {currentView === "device" && (
          <DeviceManagePage onBack={() => setCurrentView("main")} />
        )}
      </AnimatePresence>

      {/* ── Logout Confirm Dialog ── */}
      <AnimatePresence>
        {showLogoutConfirm && (
          <ConfirmDialog
            title="温馨提示"
            message="确定要退出登录吗？退出后需要重新登录才能使用全部功能。"
            cancelText="取消"
            confirmText="退出登录"
            confirmDanger
            onCancel={() => setShowLogoutConfirm(false)}
            onConfirm={() => {
              setShowLogoutConfirm(false);
              setIsLoggedIn(false);
            }}
          />
        )}
      </AnimatePresence>
    </div>
  );
}