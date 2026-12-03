import { useState, useRef, useEffect } from "react";
import { motion, AnimatePresence } from "motion/react";

let _msgUid = 0;
function uid() { return `${Date.now()}-${++_msgUid}`; }
import {
  ArrowLeft,
  Plus,
  Mic,
  Sparkles,
  Volume2,
  ChevronDown,
  ChevronRight,
  MoreVertical,
  Share2,
  ArrowUp,
  Bot,
  FlaskConical,
  CalendarDays,
  Microscope,
  CheckCircle2,
  AlertTriangle,
  XCircle,
  Clock,
  Droplets,
  Sun,
  Moon,
  FileText,
  Camera,
  Image,
  X,
  Loader2,
  WifiOff,
  CheckCircle,
  Settings,
} from "lucide-react";

import { mainChatStore } from "./mainChatStore";
import { SpriteIcon } from "./FloatingMirror";
import fairyImg from "figma:asset/5d4fddad93d27d320f58453e2e5ce1f7850d2aa7.png";
import { FaceScanPage } from "./FaceScanPage";
import { CameraDialog } from "./CameraDialog";
import { AlbumDialog } from "./AlbumDialog";
import { DeviceDetailPage } from "./DeviceDetailPage";

const photoExampleImg = "https://images.unsplash.com/photo-1573977465324-055ebffcb159?crop=entropy&cs=tinysrgb&fit=max&fm=jpg&ixid=M3w3Nzg4Nzd8MHwxfHNlYXJjaHwxfHx3b21hbiUyMHNlbGZpZSUyMG5hdHVyYWwlMjBsaWdodCUyMGZyb250JTIwZmFjZSUyMHNraW5jYXJlfGVufDF8fHx8MTc3MzkxNTI4OXww&ixlib=rb-4.1.0&q=80&w=1080&utm_source=figma&utm_medium=referral";

export type AgentId = "main" | "advisor" | "ingredient" | "calendar" | "detective" | "deepreport" | "device";

interface ChatPageProps {
  onBack: () => void;
  onViewReport: () => void;
  agentId?: AgentId;
}

interface Message {
  id: string;
  sender: "user" | "ai";
  content: string | React.ReactNode;
  timestamp: string;
  imageUrl?: string;
}

// ─── Agent meta ───────────────────────────────────────────────────────────────
const agentMeta: Record<AgentId, { name: string; color: string; Icon: React.FC<{ size?: number; strokeWidth?: number }> }> = {
  main:       { name: "魔镜精灵",      color: "#F2C4B3", Icon: ({ size }) => <SpriteIcon size={size} /> },
  advisor:    { name: "护肤顾问",      color: "#90C4A9", Icon: Sparkles },
  ingredient: { name: "成分破译师",    color: "#7BB8D4", Icon: FlaskConical },
  calendar:   { name: "肌肤日历",      color: "#F8D29D", Icon: CalendarDays },
  detective:  { name: "肌肤侦探",      color: "#C4B3F2", Icon: Microscope },
  deepreport: { name: "深层破译",      color: "#D4B06A", Icon: FileText },
  device:     { name: "设备管理",      color: "#7CBFD4", Icon: Settings },
};

// ─── Mock conversation factory ────────────────────────────────────────────────
function buildMessages(agentId: AgentId, onViewReport: () => void): Message[] {
  switch (agentId) {
    case "main":
      return [
        { id: "1", sender: "user", content: "我最近皮肤出油很严重，应该怎么护肤？", timestamp: "11:26" },
        {
          id: "2", sender: "ai", timestamp: "11:26",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                主人你好！我已经完成了今天的皮肤分析啦～已将「毛孔分析」和「成分检测」任务发给专属助手 ✨T区毛孔状况有所改善，建议继续使用当前的清洁产品哟......
              </p>
              
              {/* 深度报告卡片 - 带自下而上动画 */}
              <motion.button
                initial={{ opacity: 0, y: 30 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true, amount: 0.3 }}
                transition={{ duration: 0.5, delay: 0.3, ease: [0.22, 1, 0.36, 1] }}
                whileTap={{ scale: 0.98 }}
                onClick={onViewReport}
                style={{
                  width: "100%",
                  display: "flex",
                  alignItems: "center",
                  gap: "12px",
                  padding: "14px 16px",
                  backgroundColor: "#FFFFFF",
                  border: "1px solid #F1E6E4",
                  borderRadius: "12px",
                  cursor: "pointer",
                  boxShadow: "0 2px 8px rgba(0,0,0,0.06)",
                  textAlign: "left",
                }}
              >
                <div
                  style={{
                    width: "40px",
                    height: "40px",
                    borderRadius: "50%",
                    backgroundColor: "rgba(212,176,106,0.15)",
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    flexShrink: 0,
                  }}
                >
                  <FileText size={20} style={{ color: "#D4B06A" }} />
                </div>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontSize: "16px", fontWeight: 500, color: "#2B2B2B", marginBottom: "2px" }}>
                    深度报告
                  </div>
                  <div style={{ fontSize: "14px", color: "#999999" }}>
                    本月报告已生成，点击查看详情
                  </div>
                </div>
                <ChevronRight size={20} style={{ color: "#CCCCCC", flexShrink: 0 }} />
              </motion.button>
            </div>
          ),
        },
        { id: "3", sender: "user", content: "需要用爽肤水吗？", timestamp: "11:28" },
        {
          id: "4", sender: "ai", timestamp: "11:28",
          content: (
            <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
              需要的 ✅ 油皮推荐使用<strong>含有水杨酸或金缕梅提取物</strong>的爽肤水，能在补水的同时收敛毛孔、二次清洁。
              避免选含酒精浓度过高的产品，长期使用会导致皮肤屏障受损，出油反而更严重。
            </p>
          ),
        },
      ];

    case "advisor":
      return [
        { id: "1", sender: "user", content: "帮我规划一下日常早晚护肤步骤吧～", timestamp: "10:30" },
        {
          id: "2", sender: "ai", timestamp: "10:31",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                根据你的肤质（混合偏油、轻度敏感），我为你定制了以下方案 👇
              </p>
              <div style={{ backgroundColor: "#FFF9F7", borderRadius: "12px", padding: "14px", border: "1px solid #F2C4B330" }}>
                <div className="flex items-center gap-2 mb-3">
                  <Sun size={16} style={{ color: "#F8D29D" }} />
                  <span style={{ fontSize: "15px", fontWeight: 600, color: "#333333" }}>早间护肤</span>
                </div>
                {[
                  { step: "①", label: "温水洁面", note: "氨基酸洁面乳，30秒起泡后轻柔按摩" },
                  { step: "②", label: "化妆水", note: "含烟酰胺的爽肤水，化妆棉轻拍吸收" },
                  { step: "③", label: "精华", note: "VC 提亮精华，T区避开敏感区" },
                  { step: "④", label: "乳液", note: "轻薄水感乳液，重点补水不油腻" },
                  { step: "⑤", label: "防晒", note: "SPF50+ PA++++，出门前10分钟涂抹" },
                ].map(({ step, label, note }) => (
                  <div key={step} className="flex gap-3 mb-2 last:mb-0">
                    <span style={{ fontSize: "13px", color: "#F2C4B3", fontWeight: 600, flexShrink: 0, marginTop: "2px" }}>{step}</span>
                    <div>
                      <span style={{ fontSize: "14px", fontWeight: 600, color: "#333333" }}>{label}</span>
                      <p style={{ fontSize: "13px", color: "#888888", marginTop: "1px" }}>{note}</p>
                    </div>
                  </div>
                ))}
              </div>
              <div style={{ backgroundColor: "#F7F7FF", borderRadius: "12px", padding: "14px", border: "1px solid #C4B3F230" }}>
                <div className="flex items-center gap-2 mb-3">
                  <Moon size={16} style={{ color: "#C4B3F2" }} />
                  <span style={{ fontSize: "15px", fontWeight: 600, color: "#333333" }}>晚间护肤</span>
                </div>
                {[
                  { step: "①", label: "卸妆", note: "卸妆膏或卸���油，乳化后温水冲净" },
                  { step: "②", label: "二次清洁", note: "氨基酸洁面，比早晨多按摩 15 秒" },
                  { step: "③", label: "化妆水", note: "保湿型化妆水，可叠加湿敷 10 分钟" },
                  { step: "④", label: "功效精华", note: "周一三五用视黄醇，其余用修护精华" },
                  { step: "⑤", label: "面霜", note: "晚霜比早霜厚重点，���强修护" },
                ].map(({ step, label, note }) => (
                  <div key={step} className="flex gap-3 mb-2 last:mb-0">
                    <span style={{ fontSize: "13px", color: "#C4B3F2", fontWeight: 600, flexShrink: 0, marginTop: "2px" }}>{step}</span>
                    <div>
                      <span style={{ fontSize: "14px", fontWeight: 600, color: "#333333" }}>{label}</span>
                      <p style={{ fontSize: "13px", color: "#888888", marginTop: "1px" }}>{note}</p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ),
        },
        { id: "3", sender: "user", content: "视黄醇初次使用需要注意什么？", timestamp: "10:35" },
        {
          id: "4", sender: "ai", timestamp: "10:35",
          content: (
            <div className="space-y-3">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>初次使用视黄醇有几个关键注意事项：</p>
              {[
                { icon: "🌙", text: "仅限晚间使用，因为视黄醇会被紫外线分解且可能增加光敏感" },
                { icon: "📉", text: "从低浓度（0.025%-0.05%）开始，每周 2-3 次，身体适应后再增加频率" },
                { icon: "💧", text: "搭配保湿产品使用（三明治法），减少刺激和脱皮反应" },
                { icon: "☀️", text: "使用视黄醇期间早晨防晒必须到位，防止色素沉着加重" },
              ].map(({ icon, text }, i) => (
                <div key={i} className="flex gap-2 items-start">
                  <span style={{ fontSize: "16px", flexShrink: 0 }}>{icon}</span>
                  <p style={{ fontSize: "15px", color: "#555555", lineHeight: "1.65" }}>{text}</p>
                </div>
              ))}
            </div>
          ),
        },
      ];

    case "ingredient":
      return [
        { id: "1", sender: "user", content: "帮我分析一下这款面霜的成分，主要想知道有没有什么敏感成分 🔍", timestamp: "09:15" },
        {
          id: "2", sender: "ai", timestamp: "09:16",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                已识别到产品成分表，以下是关键成分解读 👇
              </p>
              <div className="space-y-2">
                {[
                  { name: "烟酰胺 5%", effect: "提亮肤色、控油、缩毛孔", status: "safe", note: "浓度在安全范围内，适合大多数肤质" },
                  { name: "透明质酸钠", effect: "多层次保湿、锁水", status: "safe", note: "高低双分子量配方，补水效果优异" },
                  { name: "神经酰胺 NP", effect: "修护皮肤屏障", status: "safe", note: "与皮肤天然屏障成分相同，温和安全" },
                  { name: "苯氧乙醇", effect: "防腐剂", status: "warning", note: "含量需 ≤1%，敏感肌可能出现轻微刺激" },
                  { name: "香精（Fragrance）", effect: "赋香", status: "caution", note: "敏感肌慎用，建议先做耳后测试" },
                ].map(({ name, effect, status, note }) => {
                  const cfg = {
                    safe:    { Icon: CheckCircle2,  color: "#90C4A9", bg: "rgba(144,196,169,0.1)",  label: "安全" },
                    warning: { Icon: AlertTriangle, color: "#E8A838", bg: "rgba(248,210,157,0.2)",  label: "注意" },
                    caution: { Icon: XCircle,       color: "#F5A6A6", bg: "rgba(245,166,166,0.1)",  label: "谨慎" },
                  }[status]!;
                  return (
                    <div key={name} style={{ backgroundColor: cfg.bg, borderRadius: "10px", padding: "12px 14px", border: `1px solid ${cfg.color}30` }}>
                      <div className="flex items-center justify-between mb-1">
                        <span style={{ fontSize: "15px", fontWeight: 600, color: "#333333" }}>{name}</span>
                        <div className="flex items-center gap-1">
                          <cfg.Icon size={14} style={{ color: cfg.color }} />
                          <span style={{ fontSize: "12px", color: cfg.color, fontWeight: 500 }}>{cfg.label}</span>
                        </div>
                      </div>
                      <p style={{ fontSize: "13px", color: "#777777" }}>{effect} · {note}</p>
                    </div>
                  );
                })}
              </div>
              <div style={{ backgroundColor: "#F0F9F5", borderRadius: "10px", padding: "12px 14px" }}>
                <p style={{ fontSize: "14px", color: "#5BA88A", fontWeight: 500 }}>综合评分：4.2 / 5.0 ⭐</p>
                <p style={{ fontSize: "13px", color: "#666666", marginTop: "4px" }}>整体安全性较高，敏感肌使用前建议先做 48 小时贴片测试。</p>
              </div>
            </div>
          ),
        },
        { id: "3", sender: "user", content: "烟酰胺和 VC 可以一起用吗？", timestamp: "09:20" },
        {
          id: "4", sender: "ai", timestamp: "09:20",
          content: (
            <div className="space-y-3">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                可以一起用 ✅ 过去"烟酰胺与 VC 同用会产生烟酸"的说法已被现代研究证伪。
              </p>
              <div style={{ backgroundColor: "#EEF6FF", borderRadius: "10px", padding: "12px 14px" }}>
                <p style={{ fontSize: "14px", fontWeight: 600, color: "#4A90D9", marginBottom: "6px" }}>最佳使用建议</p>
                <p style={{ fontSize: "14px", color: "#555555", lineHeight: "1.65" }}>
                  先用 <strong>VC 精华</strong>（较低 pH，需先吸收）→ 等待 5 分钟 → 再用<strong>烟酰胺</strong>产品，
                  叠加使用提亮效果会更明显。
                </p>
              </div>
            </div>
          ),
        },
      ];

    case "calendar":
      return [
        { id: "1", sender: "user", content: "本周有什么需要注意的护肤事项？", timestamp: "08:05" },
        {
          id: "2", sender: "ai", timestamp: "08:06",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                本周处���你的<strong>生理周期第 14-20 天（黄体期）</strong>，肌肤进入维��敏感阶段，以下是本周护理计划 📅
              </p>
              <div className="space-y-2">
                {[
                  { day: "周一", date: "2/24", tasks: ["🧴 氨基酸洁面", "💧 保湿精华", "🌙 修护面膜"], highlight: false, note: undefined },
                  { day: "周二", date: "2/25", tasks: ["⛔ 暂停酸类产品", "🛡️ 加强屏障修护"], highlight: true, note: "维稳期" },
                  { day: "周三", date: "2/26", tasks: ["💆 角鲨烷精华", "🌿 积雪草修护霜"], highlight: false, note: undefined },
                  { day: "今天", date: "2/27", tasks: ["🌟 补水面膜日", "���️ 防晒补涂×2"], highlight: true, note: "今天" },
                  { day: "周五", date: "2/28", tasks: ["🔬 视醇（可恢复）", "🧬 多肽精华"], highlight: false, note: undefined },
                  { day: "周六", date: "3/1",  tasks: ["💎 面膜��度护理", "🫧 去角质（T区轻柔）"], highlight: false, note: undefined },
                  { day: "周日", date: "3/2",  tasks: ["🛁 rest day，极简护肤"], highlight: false, note: undefined },
                ].map(({ day, date, tasks, highlight, note }) => (
                  <div
                    key={day}
                    className="flex gap-3 items-start p-3 rounded-[10px]"
                    style={{
                      backgroundColor: highlight ? "rgba(242,196,179,0.1)" : "#FAFAFA",
                      border: highlight ? "1px solid rgba(242,196,179,0.35)" : "1px solid #EEEEEE",
                    }}
                  >
                    <div className="flex flex-col items-center" style={{ minWidth: "36px" }}>
                      <span style={{ fontSize: "13px", fontWeight: 600, color: highlight ? "#D4967E" : "#999999" }}>{day}</span>
                      <span style={{ fontSize: "11px", color: "#BBBBBB" }}>{date}</span>
                    </div>
                    <div className="flex-1">
                      <div className="flex flex-wrap gap-1.5">
                        {tasks.map((t, i) => (
                          <span key={i} style={{ fontSize: "12px", color: "#555555", backgroundColor: "#FFFFFF", padding: "2px 8px", borderRadius: "20px", border: "1px solid #EEEEEE" }}>{t}</span>
                        ))}
                      </div>
                    </div>
                    {note && <span style={{ fontSize: "11px", color: "#F2C4B3", fontWeight: 600, flexShrink: 0 }}>{note}</span>}
                  </div>
                ))}
              </div>
            </div>
          ),
        },
        { id: "3", sender: "user", content: "面膜多久打一次比较合适？", timestamp: "08:12" },
        {
          id: "4", sender: "ai", timestamp: "08:13",
          content: (
            <div className="space-y-3">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>面膜频率建议根据类型和肤质来定：</p>
              {[
                { type: "补水面膜", freq: "每周 2-3 次", tip: "敏感期可使用，15 分钟后取下" },
                { type: "清洁面膜", freq: "每周 1 次",   tip: "维稳期暂停，T区和全脸分开使用" },
                { type: "功效面膜", freq: "每周 1-2 次", tip: "美白/抗氧类，与酸类错开使用" },
                { type: "修护面膜", freq: "根据需要",    tip: "屏障受损/晒后可天天用至恢复" },
              ].map(({ type, freq, tip }) => (
                <div key={type} className="flex justify-between items-start gap-3 p-3 rounded-[10px]" style={{ backgroundColor: "#F8F8F8" }}>
                  <div className="flex items-center gap-2">
                    <Clock size={14} style={{ color: "#F2C4B3", flexShrink: 0 }} />
                    <span style={{ fontSize: "14px", fontWeight: 600, color: "#333333" }}>{type}</span>
                  </div>
                  <div className="text-right">
                    <p style={{ fontSize: "13px", color: "#F2C4B3", fontWeight: 600 }}>{freq}</p>
                    <p style={{ fontSize: "12px", color: "#999999", marginTop: "2px" }}>{tip}</p>
                  </div>
                </div>
              ))}
            </div>
          ),
        },
      ];

    case "detective":
      return [
        { id: "1", sender: "user", content: "我的T区最近毛孔越来越大，是什么原因？", timestamp: "昨天 22:14" },
        {
          id: "2", sender: "ai", timestamp: "昨天 22:15",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                🔍 根据你近 30 天的肌肤检测数据，我锁定了以下几个可能成因：
              </p>
              <div className="space-y-3">
                {[
                  { rank: "主因", cause: "皮脂过度分泌 + 角质堆积", probability: 82, color: "#F5A6A6" },
                  { rank: "次因", cause: "胶原蛋白流失导致毛孔支撑力下降", probability: 61, color: "#F8D29D" },
                  { rank: "辅因", cause: "过度清洁破坏皮脂膜", probability: 44, color: "#90C4A9" },
                ].map(({ rank, cause, probability, color }) => (
                  <div key={rank} style={{ backgroundColor: "#FAFAFA", borderRadius: "10px", padding: "12px 14px", border: "1px solid #EEEEEE" }}>
                    <div className="flex items-center justify-between mb-2">
                      <span style={{ fontSize: "12px", fontWeight: 600, color: color, backgroundColor: color + "20", padding: "2px 8px", borderRadius: "20px" }}>{rank}</span>
                      <span style={{ fontSize: "13px", color: "#999999" }}>相关度 {probability}%</span>
                    </div>
                    <p style={{ fontSize: "14px", color: "#444444" }}>{cause}</p>
                    <div className="mt-2 h-1.5 rounded-full overflow-hidden" style={{ backgroundColor: "#EEEEEE" }}>
                      <div style={{ width: `${probability}%`, height: "100%", backgroundColor: color, borderRadius: "999px" }} />
                    </div>
                  </div>
                ))}
              </div>
              <div style={{ backgroundColor: "#EEF9F5", borderRadius: "12px", padding: "14px", border: "1px solid rgba(144,196,169,0.3)" }}>
                <p style={{ fontSize: "14px", fontWeight: 600, color: "#5BA88A", marginBottom: "8px" }}>侦探建议 · 3步收缩方案</p>
                {[
                  { icon: <Droplets size={14} />, text: "早晚用水杨酸爽肤水疏通毛孔（BHA 0.5-1%）" },
                  { icon: <Sparkles size={14} />, text: "每周 1 次泥膜深层清洁毛孔内油脂" },
                  { icon: <Sun size={14} />, text: "日间严格防晒，防止光老化导致毛孔松弛" },
                ].map(({ icon, text }, i) => (
                  <div key={i} className="flex gap-2 items-start mb-2 last:mb-0">
                    <span style={{ color: "#5BA88A", flexShrink: 0, marginTop: "3px" }}>{icon}</span>
                    <p style={{ fontSize: "14px", color: "#555555", lineHeight: "1.65" }}>{text}</p>
                  </div>
                ))}
              </div>
            </div>
          ),
        },
        { id: "3", sender: "user", content: "果酸和水杨酸哪个更适合收毛孔？", timestamp: "昨天 22:20" },
        {
          id: "4", sender: "ai", timestamp: "昨天 22:21",
          content: (
            <div className="space-y-3">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>收毛孔推荐优先选<strong>水杨酸（BHA）</strong> 💡</p>
              <div className="grid grid-cols-2 gap-2">
                {[
                  { name: "水杨酸 BHA", good: "脂溶性，能深入毛孔溶解油脂、角质栓", best: "毛孔粗大、黑头、油皮", color: "#7BB8D4" },
                  { name: "果酸 AHA",   good: "水溶性，主要作用于皮肤表面，改善粗糙暗沉", best: "细纹、肤色不均匀", color: "#90C4A9" },
                ].map(({ name, good, best, color }) => (
                  <div key={name} style={{ backgroundColor: color + "15", borderRadius: "10px", padding: "12px" }}>
                    <p style={{ fontSize: "14px", fontWeight: 600, color, marginBottom: "6px" }}>{name}</p>
                    <p style={{ fontSize: "12px", color: "#666666", lineHeight: "1.55" }}>{good}</p>
                    <p style={{ fontSize: "11px", color: color, marginTop: "6px", fontWeight: 500 }}>最适合：{best}</p>
                  </div>
                ))}
              </div>
              <p style={{ fontSize: "14px", color: "#888888", lineHeight: "1.6" }}>
                根据你的肤况，建议先专注水杨酸 4 周，再视情况引�����果酸轮换使用。两者不建议同一天叠加。
              </p>
            </div>
          ),
        },
      ];

    case "deepreport":
      return [
        { id: "1", sender: "user", content: "我想查看我的深度肤质分析报告，可以吗？", timestamp: "09:00" },
        {
          id: "2", sender: "ai", timestamp: "09:01",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                当然可以！以下是你的深度肤质分析报告 👇
              </p>
              <div className="space-y-2">
                {[
                  { title: "肤质类型", value: "混合偏油", color: "#F2C4B3" },
                  { title: "敏感程度", value: "轻度敏感", color: "#90C4A9" },
                  { title: "主要问题", value: "出油、毛孔粗大、肤色不均", color: "#F5A6A6" },
                ].map(({ title, value, color }) => (
                  <div key={title} style={{ backgroundColor: color + "10", borderRadius: "10px", padding: "12px 14px", border: "1px solid " + color }}>
                    <div className="flex items-center justify-between mb-2">
                      <span style={{ fontSize: "14px", fontWeight: 600, color: color, backgroundColor: color + "20", padding: "2px 8px", borderRadius: "20px" }}>{title}</span>
                      <span style={{ fontSize: "13px", color: "#999999" }}>相关度 100%</span>
                    </div>
                    <p style={{ fontSize: "14px", color: "#444444" }}>{value}</p>
                  </div>
                ))}
              </div>
              <div style={{ backgroundColor: "#EEF9F5", borderRadius: "12px", padding: "14px", border: "1px solid rgba(144,196,169,0.3)" }}>
                <p style={{ fontSize: "14px", fontWeight: 600, color: "#5BA88A", marginBottom: "8px" }}>综合建议</p>
                {[
                  { icon: <Droplets size={14} />, text: "早晚使用水杨酸爽肤水，帮助收缩毛孔" },
                  { icon: <Sparkles size={14} />, text: "每周 1 次泥膜深层清洁，去除毛孔内油脂" },
                  { icon: <Sun size={14} />, text: "日间严格防晒，防止光老化导致毛孔松弛" },
                ].map(({ icon, text }, i) => (
                  <div key={i} className="flex gap-2 items-start mb-2 last:mb-0">
                    <span style={{ color: "#5BA88A", flexShrink: 0, marginTop: "3px" }}>{icon}</span>
                    <p style={{ fontSize: "14px", color: "#555555", lineHeight: "1.65" }}>{text}</p>
                  </div>
                ))}
              </div>
            </div>
          ),
        },
      ];

    case "device":
      return [
        { id: "1", sender: "user", content: "帮我调整一下魔镜的亮度", timestamp: "10:15" },
        {
          id: "2", sender: "ai", timestamp: "10:15",
          content: (
            <div className="space-y-4">
              <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
                好的！我来帮你调整魔镜亮度 ✨
              </p>
              <div style={{ backgroundColor: "#F0F9FF", borderRadius: "12px", padding: "16px", border: "1px solid rgba(124,191,212,0.3)" }}>
                <div style={{ fontSize: "14px", fontWeight: 600, color: "#7CBFD4", marginBottom: "12px" }}>💡 屏幕亮度</div>
                <div style={{ display: "flex", alignItems: "center", gap: "12px", marginBottom: "8px" }}>
                  <span style={{ fontSize: "14px", color: "#666666", minWidth: "60px" }}>当前亮度</span>
                  <div style={{ flex: 1, height: "8px", backgroundColor: "#E0E0E0", borderRadius: "4px", position: "relative" }}>
                    <div style={{ width: "70%", height: "100%", backgroundColor: "#7CBFD4", borderRadius: "4px" }} />
                  </div>
                  <span style={{ fontSize: "14px", fontWeight: 600, color: "#7CBFD4" }}>70%</span>
                </div>
                <div style={{ fontSize: "12px", color: "#999999" }}>
                  你可以说"调亮一点"或"设置为50%"来调整亮度
                </div>
              </div>
              <div style={{ backgroundColor: "#F0F9FF", borderRadius: "12px", padding: "16px", border: "1px solid rgba(124,191,212,0.3)" }}>
                <div style={{ fontSize: "14px", fontWeight: 600, color: "#7CBFD4", marginBottom: "12px" }}>🔊 音量设置</div>
                <div style={{ display: "flex", alignItems: "center", gap: "12px", marginBottom: "8px" }}>
                  <span style={{ fontSize: "14px", color: "#666666", minWidth: "60px" }}>当前音量</span>
                  <div style={{ flex: 1, height: "8px", backgroundColor: "#E0E0E0", borderRadius: "4px", position: "relative" }}>
                    <div style={{ width: "50%", height: "100%", backgroundColor: "#7CBFD4", borderRadius: "4px" }} />
                  </div>
                  <span style={{ fontSize: "14px", fontWeight: 600, color: "#7CBFD4" }}>50%</span>
                </div>
                <div style={{ fontSize: "12px", color: "#999999" }}>
                  你可以说"音量调大"或"静音"来调整音量
                </div>
              </div>
            </div>
          ),
        },
        { id: "3", sender: "user", content: "调亮一点", timestamp: "10:16" },
        {
          id: "4", sender: "ai", timestamp: "10:16",
          content: (
            <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
              已为你调整亮度至 <strong style={{ color: "#7CBFD4" }}>85%</strong> ✅ 这样看起来会更清晰舒适～
            </p>
          ),
        },
      ];

    default:
      return [
        { id: "1", sender: "user", content: "你好", timestamp: "10:00" },
        { id: "2", sender: "ai", content: "你好！我是你的专属护肤助手，有什么可以帮到你的吗？", timestamp: "10:00" },
      ];
  }
}

// ── AI Message Block with expandable thinking ──
function AiMessageBlock({ msg, agentIcon }: { msg: Message; agentIcon: React.ReactNode }) {
  const [showThinking, setShowThinking] = useState(false);

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <motion.button
          whileTap={{ scale: 0.97 }}
          onClick={() => setShowThinking(!showThinking)}
          style={{
            display: "flex", alignItems: "center", gap: "6px",
            background: "none", border: "none", cursor: "pointer", padding: 0,
          }}
        >
          {agentIcon}
          <span style={{ fontSize: "14px", color: "#666666", fontWeight: 400 }}>显示思考过程</span>
          <motion.div animate={{ rotate: showThinking ? 180 : 0 }} transition={{ duration: 0.2 }}>
            <ChevronDown size={14} style={{ color: "#999999" }} />
          </motion.div>
        </motion.button>
        <button className="p-1.5 rounded-full transition-colors hover:bg-[#EEEEEE]" style={{ color: "#999999" }}>
          <Volume2 size={17} strokeWidth={2} />
        </button>
      </div>
      <AnimatePresence>
        {showThinking && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: "auto", opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.25 }}
            style={{ overflow: "hidden" }}
          >
            <div style={{
              padding: "10px 14px", borderRadius: "10px",
              backgroundColor: "#FFF9F7", border: "1px solid rgba(242,196,179,0.25)",
              fontSize: "13px", color: "#8A8A8A", lineHeight: "1.7",
              marginBottom: "8px",
            }}>
              正在分析用户需求... 调用肌肤检测模块... 生成个性化建议...
            </div>
          </motion.div>
        )}
      </AnimatePresence>
      <div
        style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75", padding: "0 2px" }}
      >
        {msg.content}
      </div>
    </div>
  );
}

// ── Helper: build bad photo rejection JSX content ──
function buildBadPhotoContent() {
  return (
    <div className="space-y-3">
      <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
        抱歉，这张照片不符合肌肤检测的要求哦～请参照以下示例重新拍摄 📸
      </p>
      <div style={{
        backgroundColor: "#F8FBF9", borderRadius: "12px", padding: "16px",
        border: "1px solid rgba(144,196,169,0.3)",
      }}>
        <div style={{ display: "flex", justifyContent: "center", marginBottom: "12px" }}>
          <img
            src={photoExampleImg}
            alt="照片示例"
            style={{ width: 160, height: 200, objectFit: "cover", borderRadius: "10px" }}
          />
        </div>
        <div style={{ display: "flex", justifyContent: "center", gap: "10px", marginBottom: "8px", flexWrap: "wrap" }}>
          {["光线充足", "正面角度", "脸部五官完整"].map((text) => (
            <div key={text} style={{ display: "flex", alignItems: "center", gap: "3px" }}>
              <CheckCircle size={13} style={{ color: "#90C4A9" }} />
              <span style={{ fontSize: "12px", color: "#4F4F4F", fontWeight: 500 }}>{text}</span>
            </div>
          ))}
        </div>
        <p style={{ fontSize: "11px", color: "#8A8A8A", textAlign: "center", lineHeight: "1.5" }}>
          搭配智能化妆镜可以快捷拍摄符合要求的照片
        </p>
      </div>
    </div>
  );
}

// ── Helper: build skin analysis JSX content ──
function buildSkinAnalysisContent(onViewReport: () => void) {
  return (
    <div className="space-y-4">
      <p style={{ color: "#333333", fontSize: "16px", lineHeight: "1.75" }}>
        已收到你的照片，正在为你进行肌肤分析 ✨
      </p>
      <div style={{ backgroundColor: "#FFF9F7", borderRadius: "12px", padding: "14px", border: "1px solid rgba(242,196,179,0.3)" }}>
        <p style={{ fontSize: "15px", fontWeight: 600, color: "#333333", marginBottom: "8px" }}>初步分析结果</p>
        <div className="space-y-2">
          {[
            { label: "肤质类型", value: "混合偏油", color: "#F2C4B3" },
            { label: "水油平衡", value: "偏油，T区明显", color: "#7BB8D4" },
            { label: "敏感度", value: "轻度敏感", color: "#90C4A9" },
            { label: "毛孔状态", value: "T区毛孔偏大", color: "#F8D29D" },
          ].map(({ label, value, color }) => (
            <div key={label} className="flex items-center justify-between" style={{ padding: "6px 0", borderBottom: "1px solid #F5F0EE" }}>
              <span style={{ fontSize: "14px", color: "#666666" }}>{label}</span>
              <span style={{ fontSize: "14px", fontWeight: 500, color }}>{value}</span>
            </div>
          ))}
        </div>
      </div>
      <p style={{ color: "#666666", fontSize: "14px", lineHeight: "1.7" }}>
        整体肤况良好，建议重点关注T区控油和毛孔管理。想了解更详细的分析数据，可以查看深度报告。
      </p>
      <motion.button
        whileTap={{ scale: 0.95 }}
        onClick={onViewReport}
        className="w-full flex items-center justify-center gap-2"
        style={{
          height: "44px", borderRadius: "8px", border: "none",
          background: "#F3CFCB", color: "#2B2B2B",
          fontSize: "16px", fontWeight: 500, cursor: "pointer",
          boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
        }}
      >
        <FileText size={18} style={{ color: "#6B4F3F" }} />
        唤醒深度报告
      </motion.button>
    </div>
  );
}

// ─── Permission Dialog ────────────────────────────────────────────────────────
function PermissionDialog({ type, onAllow, onDeny }: { type: "camera" | "album"; onAllow: () => void; onDeny: () => void }) {
  const [loading, setLoading] = useState(false);
  const isCamera = type === "camera";
  const title = isCamera ? "相机唤醒中" : "相册唤醒中";
  const desc = isCamera
    ? "魔镜需要使用你的相机权限，\n以提供拍摄和分析服务。"
    : "魔镜需要使用你的相册权限，\n以提供照片上传和分析服务。";

  const handleAllow = () => {
    setLoading(true);
    setTimeout(() => { setLoading(false); onAllow(); }, 800);
  };

  return (
    <motion.div
      initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
      transition={{ duration: 0.25 }}
      style={{ position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.6)", zIndex: 400, display: "flex", alignItems: "center", justifyContent: "center", padding: "32px" }}
    >
      <motion.div
        initial={{ scale: 0.9, opacity: 0, y: 20 }} animate={{ scale: 1, opacity: 1, y: 0 }} exit={{ scale: 0.9, opacity: 0, y: 20 }}
        transition={{ duration: 0.3, ease: [0.25, 0.8, 0.25, 1] }}
        style={{ position: "relative", width: "100%", maxWidth: "340px", backgroundColor: "#FFFFFF", borderRadius: "20px", overflow: "hidden" }}
      >
        {/* Corner decorations */}
        <div style={{ position: "absolute", top: -1, left: -1, width: 18, height: 18, borderTop: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none", zIndex: 2 }} />
        <div style={{ position: "absolute", top: -1, right: -1, width: 18, height: 18, borderTop: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none", zIndex: 2 }} />
        <div style={{ position: "absolute", bottom: -1, left: -1, width: 18, height: 18, borderBottom: "2px solid #D4B06A", borderLeft: "2px solid #D4B06A", pointerEvents: "none", zIndex: 2 }} />
        <div style={{ position: "absolute", bottom: -1, right: -1, width: 18, height: 18, borderBottom: "2px solid #D4B06A", borderRight: "2px solid #D4B06A", pointerEvents: "none", zIndex: 2 }} />
        <div style={{ position: "absolute", top: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "#D4B06A", pointerEvents: "none", zIndex: 2 }} />
        <div style={{ position: "absolute", bottom: -4, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "#D4B06A", pointerEvents: "none", zIndex: 2 }} />

        {/* Gold sparkle */}
        <motion.div style={{ position: "absolute", top: 14, left: 14, zIndex: 3, pointerEvents: "none" }} animate={{ opacity: [0.3, 0.8, 0.3], scale: [0.85, 1.15, 0.85] }} transition={{ duration: 2.5, repeat: Infinity, ease: "easeInOut" }}>
          <Sparkles size={10} style={{ color: "#D4B06A" }} />
        </motion.div>
        <motion.div style={{ position: "absolute", top: 14, right: 14, zIndex: 3, pointerEvents: "none" }} animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.9, 1.1, 0.9] }} transition={{ duration: 3, delay: 0.8, repeat: Infinity, ease: "easeInOut" }}>
          <Sparkles size={8} style={{ color: "#D4B06A" }} />
        </motion.div>

        {/* Top decorative banner */}
        <div style={{ background: "linear-gradient(180deg, #FFF0ED 0%, #FFF7F5 60%, #FFFFFF 100%)", padding: "32px 24px 20px", textAlign: "center" }}>
          <div style={{
            width: 72, height: 72, borderRadius: "16px",
            background: "linear-gradient(135deg, #F3CFCB 0%, #F8E0DA 100%)",
            margin: "0 auto", display: "flex", alignItems: "center", justifyContent: "center",
            boxShadow: "0 4px 12px rgba(243,207,203,0.4)",
          }}>
            {isCamera
              ? <Camera size={36} style={{ color: "#FFFFFF" }} strokeWidth={1.8} />
              : <Image size={36} style={{ color: "#FFFFFF" }} strokeWidth={1.8} />
            }
          </div>
        </div>

        {/* Content */}
        <div style={{ padding: "20px 28px 28px", textAlign: "center" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "center", gap: "8px", marginBottom: "12px" }}>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
            <h3 style={{ fontSize: "20px", fontWeight: 600, color: "#2B2B2B" }}>{title}</h3>
            <Sparkles size={14} style={{ color: "#D4B06A" }} />
          </div>
          <p style={{ fontSize: "14px", color: "#666666", lineHeight: "1.7", whiteSpace: "pre-line", marginBottom: "24px" }}>{desc}</p>
          <button
            onClick={handleAllow} disabled={loading}
            style={{
              width: "100%", padding: "14px", backgroundColor: "#F3CFCB", color: "#2B2B2B",
              fontSize: "16px", fontWeight: 500, border: "1px solid rgba(212,176,106,0.3)",
              borderRadius: "8px", cursor: loading ? "default" : "pointer",
              boxShadow: "0 2px 8px rgba(212,176,106,0.25)",
              opacity: loading ? 0.7 : 1, transition: "all 0.2s", marginBottom: "12px",
            }}
          >
            {loading ? (isCamera ? "相机唤醒中..." : "相册唤醒中...") : "同意唤醒"}
          </button>
          <button onClick={onDeny} style={{ background: "none", border: "none", color: "#8A8A8A", fontSize: "14px", cursor: "pointer", padding: "8px" }}>
            先不开启
          </button>
        </div>
      </motion.div>
    </motion.div>
  );
}

// ─── Component ────────────────────────────────────────────────────────────────
export function ChatPage({ onBack, onViewReport, agentId = "main" }: ChatPageProps) {
  const [inputValue, setInputValue] = useState("");
  const [showPlusMenu, setShowPlusMenu] = useState(false);
  const [showPermissionDialog, setShowPermissionDialog] = useState(false);
  const [showAlbumPermissionDialog, setShowAlbumPermissionDialog] = useState(false);
  const [showFaceScan, setShowFaceScan] = useState(false);
  const isMain = agentId === "main";
  const isDevice = agentId === "device";
  const [showDeviceList, setShowDeviceList] = useState(false);
  const [showDeviceDetail, setShowDeviceDetail] = useState(false);
  const [selectedDeviceName, setSelectedDeviceName] = useState("");
  const mapStoreMsg = (m: { id: string; sender: "user" | "ai"; text: string; timestamp: string; imageUrl?: string }): Message => ({
    id: m.id,
    sender: m.sender,
    content: m.text === "__skin_analysis__" ? buildSkinAnalysisContent(onViewReport) : m.text === "__bad_photo__" ? buildBadPhotoContent() : m.text,
    timestamp: m.timestamp,
    imageUrl: m.imageUrl,
  });
  const [messages, setMessages] = useState<Message[]>(() =>
    isMain
      ? mainChatStore.get().map(mapStoreMsg)
      : []
  );
  const [previewImage, setPreviewImage] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  // ── Error/Exception states ──
  type ErrorDialogType = "network-loading" | "device-offline" | null;
  const [showHistoryDevices, setShowHistoryDevices] = useState(false);
  const [errorDialog, setErrorDialog] = useState<ErrorDialogType>(null);
  const [topBanner, setTopBanner] = useState<string | null>(null);
  const [showPhotoExample, setShowPhotoExample] = useState(false);

  const meta = agentMeta[agentId];
  const AgentIcon = meta.Icon;

  const [agentName, setAgentName] = useState(meta.name);
  const [isEditingName, setIsEditingName] = useState(false);
  const nameInputRef = useRef<HTMLInputElement>(null);

  const messagesEndRef = useRef<HTMLDivElement>(null);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  useEffect(() => { scrollToBottom(); }, [messages]);

  useEffect(() => {
    if (!isMain) return;
    const unsub = mainChatStore.subscribe(() => {
      setMessages(
        mainChatStore.get().map(mapStoreMsg)
      );
    });
    return unsub;
  }, [isMain]);

  useEffect(() => {
    if (isEditingName) {
      setTimeout(() => nameInputRef.current?.focus(), 30);
    }
  }, [isEditingName]);

  const handleSend = () => {
    if (!inputValue.trim()) return;
    const now = new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    if (isMain) {
      mainChatStore.add({ id: uid(), sender: "user", text: inputValue, timestamp: now });
      setInputValue("");
      setTimeout(() => {
        mainChatStore.add({
          id: uid(),
          sender: "ai",
          text: `${meta.name}正在为你分析，请稍候…`,
          timestamp: now,
        });
      }, 900);
    } else {
      const newMessage: Message = {
        id: uid(),
        sender: "user",
        content: inputValue,
        timestamp: now,
      };
      setMessages((prev) => [...prev, newMessage]);
      setInputValue("");
      setTimeout(() => {
        const aiResponse: Message = {
          id: uid(),
          sender: "ai",
          content: `${meta.name}正在分析您的问题，请稍候…`,
          timestamp: now,
        };
        setMessages((prev) => [...prev, aiResponse]);
      }, 1000);
    }
  };

  // ── Send image message ──
  const handleSendImage = (imageUrl: string) => {
    const now = new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    const imgMsg: Message = {
      id: uid(),
      sender: "user",
      content: "",
      timestamp: now,
      imageUrl,
    };
    if (isMain) {
      mainChatStore.add({ id: imgMsg.id, sender: "user", text: "", timestamp: now, imageUrl });
    } else {
      setMessages((prev) => [...prev, imgMsg]);
    }

    // AI response with deep report entry
    setTimeout(() => {
      const aiId = uid();
      const aiContent = buildSkinAnalysisContent(onViewReport);
      if (isMain) {
        mainChatStore.add({ id: aiId, sender: "ai", text: "__skin_analysis__", timestamp: now });
      } else {
        setMessages((prev) => [...prev, { id: aiId, sender: "ai", timestamp: now, content: aiContent }]);
      }
    }, 1500);
  };

  // ── Send bad/invalid image (triggers rejection + photo example) ──
  const handleSendBadImage = (imageUrl: string) => {
    const now = new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    const imgMsg: Message = {
      id: uid(),
      sender: "user",
      content: "",
      timestamp: now,
      imageUrl,
    };
    if (isMain) {
      mainChatStore.add({ id: imgMsg.id, sender: "user", text: "", timestamp: now, imageUrl });
    } else {
      setMessages((prev) => [...prev, imgMsg]);
    }

    // AI rejection response with photo example
    setTimeout(() => {
      const aiId = uid();
      const aiContent = buildBadPhotoContent();
      if (isMain) {
        mainChatStore.add({ id: aiId, sender: "ai", text: "__bad_photo__", timestamp: now });
      } else {
        setMessages((prev) => [...prev, { id: aiId, sender: "ai", timestamp: now, content: aiContent }]);
      }
    }, 1200);
  };

  // ── Handle file input for album upload ──
  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      const url = URL.createObjectURL(file);
      handleSendImage(url);
    }
    e.target.value = "";
  };

  const hasInput = inputValue.trim().length > 0;

  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#FFFFFF", color: "#333333", position: "relative" }}>
      {/* ── Page Corner Line Decorations ── */}
      <div style={{ position: "absolute", top: 8, left: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", top: 8, right: 8, width: 24, height: 24, borderTop: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, left: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderLeft: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      <div style={{ position: "absolute", bottom: 8, right: 8, width: 24, height: 24, borderBottom: "1.5px solid rgba(212,176,106,0.35)", borderRight: "1.5px solid rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      {/* Top center diamond */}
      <div style={{ position: "absolute", top: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      {/* Bottom center diamond */}
      <div style={{ position: "absolute", bottom: 5, left: "50%", transform: "translateX(-50%) rotate(45deg)", width: 5, height: 5, backgroundColor: "rgba(212,176,106,0.35)", pointerEvents: "none", zIndex: 50 }} />
      {/* ── Gold Sparkle Stars ── */}
      <motion.div style={{ position: "absolute", top: 80, right: 16, zIndex: 50, pointerEvents: "none" }} animate={{ opacity: [0.2, 0.7, 0.2], scale: [0.85, 1.15, 0.85] }} transition={{ duration: 3.5, repeat: Infinity, ease: "easeInOut" }}>
        <Sparkles size={10} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div style={{ position: "absolute", top: 140, left: 12, zIndex: 50, pointerEvents: "none" }} animate={{ opacity: [0.15, 0.55, 0.15], scale: [0.9, 1.1, 0.9] }} transition={{ duration: 4, delay: 1.2, repeat: Infinity, ease: "easeInOut" }}>
        <Sparkles size={8} style={{ color: "#D4B06A" }} />
      </motion.div>
      <motion.div style={{ position: "absolute", bottom: 120, right: 20, zIndex: 50, pointerEvents: "none" }} animate={{ opacity: [0.2, 0.6, 0.2], scale: [0.8, 1.12, 0.8] }} transition={{ duration: 3, delay: 0.6, repeat: Infinity, ease: "easeInOut" }}>
        <Sparkles size={9} style={{ color: "#D4B06A" }} />
      </motion.div>

      {/* ── Status Bar ── */}
      <div className="px-6 pt-3 pb-1 flex justify-between items-center z-20" style={{ backgroundColor: "#FDF0EB", fontSize: "12px", color: "#C4917E" }}>
        <span>11:26</span>
        {isDevice ? (
          <div className="flex items-center gap-2" style={{ fontSize: "11px" }}>
            <div className="flex items-center gap-1">
              <span style={{ color: "#2B2B2B", fontWeight: 500 }}>魔镜</span>
              <div style={{ width: 4, height: 4, borderRadius: "50%", backgroundColor: "#90C4A9" }} />
            </div>
            <span style={{ color: "#F2C4B3", fontWeight: 600 }}>79%</span>
          </div>
        ) : (
          <span>79%</span>
        )}
      </div>

      {/* ── Header ── */}
      <header className="flex items-center px-4 sticky top-0 z-10" style={{ height: "60px", backgroundColor: "#FDF0EB", borderBottom: "none" }}>
        <button onClick={onBack} className="p-2 -ml-2 rounded-full transition-colors active:scale-95" style={{ color: "#C4917E" }}>
          <ArrowLeft size={24} strokeWidth={2} />
        </button>
        <div
          className="w-8 h-8 rounded-full flex items-center justify-center mx-2 flex-shrink-0"
          style={{
            backgroundColor: "#FFFFFF",
            border: "2px solid rgba(242,196,179,0.6)",
            boxShadow: "0 0 0 3px rgba(242,196,179,0.15)",
            overflow: "hidden",
          }}
        >
          {isMain
            ? <img src={fairyImg} alt="魔镜精灵" style={{ width: 28, height: 28, objectFit: "contain", display: "block" }} />
            : <AgentIcon size={16} strokeWidth={1.8} style={{ color: meta.color }} />
          }
        </div>

        {/* Tappable title + AI disclaimer */}
        <div className="flex-1 min-w-0 flex flex-col justify-center" style={{ gap: "1px" }}>
          {isEditingName ? (
            <input
              ref={nameInputRef}
              value={agentName}
              onChange={(e) => setAgentName(e.target.value)}
              onBlur={() => setIsEditingName(false)}
              onKeyDown={(e) => { if (e.key === "Enter") setIsEditingName(false); }}
              style={{
                fontSize: "17px", fontWeight: 600, color: "#333333",
                border: "none", outline: "none", background: "transparent",
                borderBottom: "1.5px solid rgba(51,51,51,0.3)",
                padding: "0 2px", width: "100%", caretColor: "#333333",
                fontFamily: "'Noto Serif SC', serif",
              }}
            />
          ) : (
            <button
              onClick={() => setIsEditingName(true)}
              style={{
                fontSize: "17px", fontWeight: 600, color: "#333333",
                background: "none", border: "none", cursor: "text",
                textAlign: "left", padding: 0, overflow: "hidden",
                textOverflow: "ellipsis", whiteSpace: "nowrap",
                fontFamily: "'Noto Serif SC', serif",
              }}
            >
              {agentName}
            </button>
          )}
          <span style={{ fontSize: "11px", color: "rgba(196,145,126,0.7)", lineHeight: 1, letterSpacing: "0.01em" }}>
            由魔镜精灵施法生成
          </span>
        </div>

        {isDevice ? (
          <button onClick={() => setShowDeviceList(true)} className="p-2 rounded-full transition-colors active:scale-95" style={{ color: "#666666" }}>
            <MoreVertical size={20} strokeWidth={2} />
          </button>
        ) : (
          <div style={{ width: 8 }} />
        )}
      </header>

      {/* ── Chat Area ── */}
      <div className="flex-1 overflow-y-auto no-scrollbar px-5 py-5 space-y-8 pb-6" style={{ backgroundColor: "#FFFFFF" }}>
        {messages.map((msg) => (
          <motion.div
            key={msg.id}
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.2 }}
            className={`flex w-full ${msg.sender === "user" ? "justify-end" : "justify-start"}`}
          >
            <div className={`${msg.sender === "user" ? "max-w-[82%]" : "w-full"}`}>
              {msg.sender === "user" ? (
                <div>
                  {msg.imageUrl && (
                    <motion.div
                      whileTap={{ scale: 0.97 }}
                      onClick={() => setPreviewImage(msg.imageUrl!)}
                      style={{
                        marginBottom: msg.content ? "8px" : 0,
                        borderRadius: "16px", borderTopRightRadius: "6px",
                        overflow: "hidden", cursor: "pointer",
                        maxWidth: "200px", border: "2px solid rgba(243,207,203,0.4)",
                      }}
                    >
                      <img
                        src={msg.imageUrl}
                        alt="用户图片"
                        style={{ width: "100%", display: "block", objectFit: "cover", maxHeight: "240px" }}
                      />
                    </motion.div>
                  )}
                  {msg.content && (
                    <div
                      className="px-5 py-3.5 rounded-[20px] rounded-tr-[6px]"
                      style={{ backgroundColor: "#FAE8DF", color: "#7A4030", fontSize: "16px", lineHeight: "1.75", wordBreak: "break-word" }}
                    >
                      {msg.content}
                    </div>
                  )}
                </div>
              ) : (
                <AiMessageBlock msg={msg} agentIcon={<AgentIcon size={15} strokeWidth={2} style={{ color: meta.color }} />} />
              )}
            </div>
          </motion.div>
        ))}
        <div ref={messagesEndRef} />
      </div>

      {/* ── Input Area ── */}
      <div className="sticky bottom-0 px-4 pb-8 pt-3" style={{ backgroundColor: "#FFFFFF" }}>
        <div
          className="flex flex-col gap-0"
          style={{ backgroundColor: "#FFFFFF", borderRadius: "24px", border: "1px solid #EEEEEE", boxShadow: "0 4px 24px 0 rgba(0,0,0,0.10), 0 1.5px 6px 0 rgba(0,0,0,0.06)", overflow: "hidden" }}
        >
          <div className="px-5 pt-4 pb-2">
            <input
              type="text"
              value={inputValue}
              onChange={(e) => setInputValue(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && handleSend()}
              placeholder={`问问${agentName}`}
              className="w-full bg-transparent focus:outline-none"
              style={{ fontSize: "16px", color: "#333333", caretColor: meta.color }}
            />
          </div>
          <div className="flex items-center px-3 pb-3 pt-1">
            <button
              onClick={() => setShowPlusMenu(!showPlusMenu)}
              className="p-2 rounded-full transition-colors hover:bg-[#EEEEEE]"
              style={{ color: "#666666" }}
            >
              <Plus size={22} strokeWidth={2} />
            </button>
            <div className="flex-1" />
            <motion.button
              key={hasInput ? "send" : "mic"}
              initial={{ scale: 0.8, opacity: 0 }}
              animate={{ scale: 1, opacity: 1 }}
              transition={{ duration: 0.15 }}
              onClick={hasInput ? handleSend : undefined}
              className="p-2 rounded-full transition-all active:scale-95"
              style={{ backgroundColor: hasInput ? meta.color : "transparent", color: hasInput ? "#FFFFFF" : "#666666" }}
            >
              {hasInput ? <ArrowUp size={22} strokeWidth={2.5} /> : <Mic size={22} strokeWidth={2} />}
            </motion.button>
          </div>
        </div>
      </div>

      {/* ── Photo Upload Menu ── */}
      <AnimatePresence>
        {showPlusMenu && (
          <>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              onClick={() => setShowPlusMenu(false)}
              style={{ position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.3)", zIndex: 100 }}
            />
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: 20 }}
              transition={{ type: "spring", damping: 25, stiffness: 300 }}
              style={{
                position: "fixed", bottom: 140, left: 20,
                backgroundColor: "#FFFFFF", borderRadius: "16px",
                boxShadow: "0 8px 24px rgba(0,0,0,0.15)",
                zIndex: 101, overflow: "hidden",
              }}
            >
              <button
                onClick={() => { setShowPlusMenu(false); setShowPermissionDialog(true); }}
                style={{
                  display: "flex", alignItems: "center", gap: "12px",
                  padding: "16px 20px", width: "200px",
                  backgroundColor: "transparent", border: "none",
                  borderBottom: "1px solid #F0F0F0",
                  cursor: "pointer", textAlign: "left",
                }}
              >
                <Camera size={20} style={{ color: "#666666" }} />
                <span style={{ fontSize: "15px", color: "#333333" }}>拍摄照片</span>
              </button>
              <button
                onClick={() => { setShowPlusMenu(false); setShowAlbumPermissionDialog(true); }}
                style={{
                  display: "flex", alignItems: "center", gap: "12px",
                  padding: "16px 20px", width: "200px",
                  backgroundColor: "transparent", border: "none",
                  cursor: "pointer", textAlign: "left",
                }}
              >
                <Image size={20} style={{ color: "#666666" }} />
                <span style={{ fontSize: "15px", color: "#333333" }}>上传照片</span>
              </button>
            </motion.div>
          </>
        )}
      </AnimatePresence>

      {/* ── Camera Permission Dialog ── */}
      <AnimatePresence>
        {showPermissionDialog && (
          <CameraDialog
            onAllow={() => { setShowPermissionDialog(false); setShowFaceScan(true); }}
            onDeny={() => setShowPermissionDialog(false)}
          />
        )}
      </AnimatePresence>

      {/* ── Album Permission Dialog ���─ */}
      <AnimatePresence>
        {showAlbumPermissionDialog && (
          <AlbumDialog
            onAllow={() => { setShowAlbumPermissionDialog(false); fileInputRef.current?.click(); }}
            onDeny={() => setShowAlbumPermissionDialog(false)}
          />
        )}
      </AnimatePresence>

      {/* ── Face Scan Page ── */}
      <AnimatePresence>
        {showFaceScan && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.25 }}
            style={{ position: "absolute", inset: 0, zIndex: 300 }}
          >
            <FaceScanPage onClose={(captured?: boolean) => {
              setShowFaceScan(false);
              if (captured) {
                handleSendImage("https://images.unsplash.com/photo-1599683064250-4f96e6b1379b?crop=entropy&cs=tinysrgb&fit=max&fm=jpg&ixid=M3w3Nzg4Nzd8MHwxfHNlYXJjaHwxfHx3b21hbiUyMGZhY2UlMjBjbG9zZXVwJTIwc2tpbmNhcmUlMjBuYXR1cmFsfGVufDF8fHx8MTc3MzkwNzQ1NXww&ixlib=rb-4.1.0&q=80&w=1080&utm_source=figma&utm_medium=referral");
              }
            }} />
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── Top Banner (network/device offline) ── */}
      <AnimatePresence>
        {topBanner && (
          <motion.div
            initial={{ y: -40, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            exit={{ y: -40, opacity: 0 }}
            transition={{ duration: 0.25 }}
            style={{
              position: "absolute", top: 0, left: 0, right: 0, zIndex: 300,
              backgroundColor: "#F5A6A6",
              padding: "10px 16px",
              textAlign: "center",
              fontSize: "14px", fontWeight: 500, color: "#FFFFFF",
            }}
          >
            {topBanner}
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── Error/Exception Dialogs ── */}
      <AnimatePresence>
        {errorDialog && (
          <>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              onClick={() => { setErrorDialog(null); setTopBanner(null); }}
              style={{ position: "absolute", inset: 0, backgroundColor: "rgba(0,0,0,0.35)", zIndex: 250 }}
            />
            <motion.div
              initial={{ opacity: 0, scale: 0.92 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.92 }}
              transition={{ type: "spring", damping: 25, stiffness: 300 }}
              style={{
                position: "absolute", top: 0, left: 0, right: 0, bottom: 0,
                display: "flex", alignItems: "center", justifyContent: "center",
                zIndex: 251, pointerEvents: "none",
              }}
            >
              <div style={{
                width: "calc(100% - 64px)", maxWidth: "340px",
                backgroundColor: "#FFFFFF",
                borderRadius: "12px",
                padding: "32px 24px 28px",
                boxShadow: "0 8px 32px rgba(0,0,0,0.12)",
                pointerEvents: "auto",
                position: "relative",
              }}>
                {/* Close button (for dialogs that have it) */}
                {(errorDialog === "network-loading" || errorDialog === "device-offline") && (
                  <button
                    onClick={() => { setErrorDialog(null); setTopBanner(null); }}
                    style={{
                      position: "absolute", top: 14, right: 14,
                      background: "none", border: "none", cursor: "pointer",
                      color: "#CCCCCC", padding: 0,
                    }}
                  >
                    <X size={20} strokeWidth={2} />
                  </button>
                )}

                {/* Icon */}
                <div style={{ display: "flex", justifyContent: "center", marginBottom: "16px" }}>
                  <div style={{ width: 48, height: 48, position: "relative" }}>
                    <svg width="48" height="48" viewBox="0 0 48 48">
                      <circle cx="24" cy="24" r="20" fill="none" stroke="#F8E8E4" strokeWidth="3" />
                      <motion.circle
                        cx="24" cy="24" r="20" fill="none"
                        stroke="#F3CFCB" strokeWidth="3"
                        strokeLinecap="round"
                        strokeDasharray="31.4 94.2"
                        animate={{ rotate: [0, 360] }}
                        transition={{ duration: 1.2, repeat: Infinity, ease: "linear" }}
                        style={{ transformOrigin: "24px 24px" }}
                      />
                    </svg>
                  </div>
                </div>

                {/* Message text */}
                <p style={{
                  fontSize: "15px", color: "#4F4F4F", textAlign: "center",
                  lineHeight: "1.6", marginBottom: "0",
                }}>
                  {errorDialog === "network-loading" && "网络开小差啦，请检查连接"}
                  {errorDialog === "device-offline" && "设备已掉线，请重新连接哦"}
                </p>

                {/* History devices for device-offline */}
                {errorDialog === "device-offline" && (
                  <div style={{ marginTop: "20px", width: "100%" }}>
                    <motion.button
                      onClick={() => setShowHistoryDevices(!showHistoryDevices)}
                      style={{
                        width: "100%", display: "flex", alignItems: "center", justifyContent: "center", gap: "6px",
                        background: "none", border: "none", cursor: "pointer",
                        fontSize: "13px", color: "#8A8A8A", padding: "4px 0",
                      }}
                    >
                      <span>查找历史设备</span>
                      <motion.div animate={{ rotate: showHistoryDevices ? 180 : 0 }} transition={{ duration: 0.2 }}>
                        <ChevronDown size={14} style={{ color: "#8A8A8A" }} />
                      </motion.div>
                    </motion.button>
                    <AnimatePresence>
                      {showHistoryDevices && (
                        <motion.div
                          initial={{ height: 0, opacity: 0 }}
                          animate={{ height: "auto", opacity: 1 }}
                          exit={{ height: 0, opacity: 0 }}
                          transition={{ duration: 0.2 }}
                          style={{ overflow: "hidden" }}
                        >
                          <div style={{ paddingTop: "8px", display: "flex", flexDirection: "column", gap: "8px" }}>
                            {[
                              { name: "魔镜 Pro (客厅)", mac: "AA:BB:CC:11:22" },
                              { name: "魔镜 Mini (卧室)", mac: "DD:EE:FF:33:44" },
                            ].map((device) => (
                              <motion.button
                                key={device.mac}
                                whileTap={{ scale: 0.97 }}
                                onClick={() => { setErrorDialog(null); setTopBanner(null); setShowHistoryDevices(false); }}
                                style={{
                                  width: "100%", display: "flex", alignItems: "center", justifyContent: "space-between",
                                  padding: "10px 12px", borderRadius: "8px",
                                  backgroundColor: "#FFF8F5", border: "1px solid #F1E6E4",
                                  cursor: "pointer",
                                }}
                              >
                                <div style={{ textAlign: "left" }}>
                                  <div style={{ fontSize: "14px", color: "#2B2B2B", fontWeight: 500 }}>{device.name}</div>
                                  <div style={{ fontSize: "11px", color: "#AAAAAA", marginTop: "2px" }}>{device.mac}</div>
                                </div>
                                <span style={{ fontSize: "12px", color: "#F2C4B3", fontWeight: 500 }}>重新连接</span>
                              </motion.button>
                            ))}
                          </div>
                        </motion.div>
                      )}
                    </AnimatePresence>
                  </div>
                )}
              </div>
            </motion.div>
          </>
        )}
      </AnimatePresence>

      {/* ── Photo Example Dialog ── */}
      <AnimatePresence>
        {showPhotoExample && (
          <>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              onClick={() => setShowPhotoExample(false)}
              style={{ position: "absolute", inset: 0, backgroundColor: "rgba(0,0,0,0.35)", zIndex: 250 }}
            />
            <motion.div
              initial={{ opacity: 0, scale: 0.92 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.92 }}
              transition={{ type: "spring", damping: 25, stiffness: 300 }}
              style={{
                position: "absolute", top: 0, left: 0, right: 0, bottom: 0,
                display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center",
                zIndex: 251, pointerEvents: "none",
              }}
            >
              <div style={{
                width: "calc(100% - 48px)", maxWidth: "360px",
                backgroundColor: "#FFFFFF",
                borderRadius: "12px",
                padding: "28px 24px 24px",
                boxShadow: "0 8px 32px rgba(0,0,0,0.12)",
                pointerEvents: "auto",
              }}>
                <h3 style={{
                  fontSize: "17px", fontWeight: 600, color: "#2B2B2B",
                  textAlign: "center", marginBottom: "16px",
                }}>
                  照片示例
                </h3>
                <div style={{ display: "flex", justifyContent: "center", marginBottom: "16px" }}>
                  <img
                    src="https://images.unsplash.com/photo-1688597168861-b2d5f521cca6?crop=entropy&cs=tinysrgb&fit=max&fm=jpg&ixid=M3w3Nzg4Nzd8MHwxfHNlYXJjaHwxfHx3b21hbiUyMHNlbGZpZSUyMG5hdHVyYWwlMjBsaWdodCUyMGZyb250JTIwZmFjZSUyMGNsZWFyfGVufDF8fHx8MTc3MzkwMzU4MXww&ixlib=rb-4.1.0&q=80&w=1080&utm_source=figma&utm_medium=referral"
                    alt="照片示例"
                    style={{ width: 180, height: 220, objectFit: "cover", borderRadius: "12px" }}
                  />
                </div>
                <div style={{ display: "flex", justifyContent: "center", gap: "12px", marginBottom: "12px", flexWrap: "wrap" }}>
                  {["光线充足", "正面角度", "脸部五官完整"].map((text) => (
                    <div key={text} style={{ display: "flex", alignItems: "center", gap: "4px" }}>
                      <CheckCircle size={14} style={{ color: "#90C4A9" }} />
                      <span style={{ fontSize: "13px", color: "#4F4F4F", fontWeight: 500 }}>{text}</span>
                    </div>
                  ))}
                </div>
                <p style={{ fontSize: "12px", color: "#8A8A8A", textAlign: "center", lineHeight: "1.6" }}>
                  搭配智能化妆镜可以快捷拍摄符合要求的照片
                </p>
              </div>
              <button
                onClick={() => setShowPhotoExample(false)}
                style={{
                  marginTop: "16px", width: 36, height: 36, borderRadius: "50%",
                  border: "1.5px solid #CCCCCC", backgroundColor: "transparent",
                  display: "flex", alignItems: "center", justifyContent: "center",
                  cursor: "pointer", pointerEvents: "auto",
                }}
              >
                <X size={16} style={{ color: "#CCCCCC" }} strokeWidth={2} />
              </button>
            </motion.div>
          </>
        )}
      </AnimatePresence>

      {/* ── Hidden file input for album ── */}
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        onChange={handleFileSelect}
        style={{ display: "none" }}
      />

      {/* ── Image Preview Lightbox ── */}
      <AnimatePresence>
        {previewImage && (
          <>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              onClick={() => setPreviewImage(null)}
              style={{ position: "fixed", inset: 0, backgroundColor: "rgba(0,0,0,0.85)", zIndex: 400 }}
            />
            <motion.div
              initial={{ opacity: 0, scale: 0.8 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.8 }}
              transition={{ type: "spring", damping: 25, stiffness: 300 }}
              onClick={() => setPreviewImage(null)}
              style={{
                position: "fixed", inset: 0, zIndex: 401,
                display: "flex", alignItems: "center", justifyContent: "center",
                padding: "24px",
              }}
            >
              <img
                src={previewImage}
                alt="预览"
                style={{
                  maxWidth: "100%", maxHeight: "80vh",
                  borderRadius: "12px", objectFit: "contain",
                  boxShadow: "0 8px 32px rgba(0,0,0,0.3)",
                }}
              />
              <button
                onClick={(e) => { e.stopPropagation(); setPreviewImage(null); }}
                style={{
                  position: "absolute", top: 48, right: 20,
                  width: 36, height: 36, borderRadius: "50%",
                  backgroundColor: "rgba(255,255,255,0.15)", border: "1px solid rgba(255,255,255,0.3)",
                  display: "flex", alignItems: "center", justifyContent: "center",
                  cursor: "pointer",
                }}
              >
                <X size={18} style={{ color: "#FFFFFF" }} strokeWidth={2} />
              </button>
            </motion.div>
          </>
        )}
      </AnimatePresence>

      {/* Device List Dialog (for device agent) */}
      <AnimatePresence>
        {isDevice && showDeviceList && (
          <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
            className="fixed inset-0 flex items-center justify-center z-[300]"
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

              {/* Device Items */}
              {[
                { id: "1", name: "卧室镜", connected: true },
                { id: "2", name: "新魔镜", connected: false },
              ].map((d) => (
                <motion.button
                  key={d.id}
                  whileTap={{ scale: 0.98 }}
                  onClick={() => {
                    setSelectedDeviceName(d.name);
                    setShowDeviceList(false);
                    setShowDeviceDetail(true);
                  }}
                  style={{
                    backgroundColor: "#FFFFFF", borderRadius: 12, padding: "14px 16px", marginBottom: 10,
                    border: "1px solid #F1E6E4", width: "100%", cursor: "pointer",
                    textAlign: "left",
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
                      <span style={{ fontSize: "15px", fontWeight: 500, color: "#2B2B2B", flex: 1 }}>{d.name}</span>
                      <Settings size={14} style={{ color: "#8A8A8A" }} />
                    </div>
                  </div>
                  
                  <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
                    <div style={{ fontSize: "12px", color: d.connected ? "#90C4A9" : "#8A8A8A", display: "flex", alignItems: "center", gap: 4 }}>
                      <div style={{ width: 5, height: 5, borderRadius: "50%", backgroundColor: d.connected ? "#90C4A9" : "#8A8A8A" }} />
                      {d.connected ? "已连接" : "未连接"}
                    </div>
                    {!d.connected && (
                      <motion.div whileTap={{ scale: 0.95 }}
                        onClick={(e) => {
                          e.stopPropagation();
                        }}
                        style={{
                          height: 28, padding: "0 14px", borderRadius: 14,
                          border: "1px solid #F3CFCB", backgroundColor: "#FFF6F4",
                          fontSize: "12px", fontWeight: 500, color: "#C4917E", cursor: "pointer",
                        }}>连接</motion.div>
                    )}
                  </div>
                </motion.button>
              ))}
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Device Detail Page */}
      <AnimatePresence>
        {showDeviceDetail && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.25 }}
            style={{ position: "absolute", inset: 0, zIndex: 400 }}
          >
            <DeviceDetailPage
              deviceName={selectedDeviceName}
              onBack={() => setShowDeviceDetail(false)}
            />
          </motion.div>
        )}
      </AnimatePresence>

    </div>
  );
}