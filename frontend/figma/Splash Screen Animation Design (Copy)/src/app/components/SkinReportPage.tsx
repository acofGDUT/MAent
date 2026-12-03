import { useState } from "react";
import { ChevronLeft, X } from "lucide-react";
import { motion, AnimatePresence } from "motion/react";
import faceImage from "figma:asset/2542069d5c8adbcc7bdb06eeeff17f7e319d23ed.png";
import {
  RadarChart,
  PolarGrid,
  PolarAngleAxis,
  Radar,
  ResponsiveContainer,
} from "recharts";

// ─── Types ───────────────────────────────────────────────────────────────────
type Severity = "mild" | "moderate" | "severe";

interface Problem {
  id: string;
  label: string;
  area: string;
  severity: Severity;
  /** Button center position as % of face-section container */
  btnLeft: number;
  btnTop: number;
  /** Face anchor point as % of face-section container */
  anchorLeft: number;
  anchorTop: number;
  description: string;
  cause: string;
  advice: string;
}

const SEVERITY: Record<Severity, { label: string; color: string; bg: string }> = {
  mild:     { label: "轻度", color: "#90C4A9", bg: "rgba(144,196,169,0.12)" },
  moderate: { label: "中度", color: "#E8A840", bg: "rgba(232,168,64,0.12)"  },
  severe:   { label: "重度", color: "#F5A6A6", bg: "rgba(245,166,166,0.12)" },
};

// ─── Problem Data ─────────────────────────────────────────────────────────────
const problems: Problem[] = [
  {
    id: "oil",
    label: "出油",
    area: "额头",
    severity: "moderate",
    btnLeft: 7,  btnTop: 19,
    anchorLeft: 46, anchorTop: 26,
    description: "额头T区油脂分泌旺盛，皮脂腺活跃，肤表可见明显油光。",
    cause: "皮脂腺分泌过旺，常见于混合型或油性肌肤。压力、饮食及激素水平变化均会加剧出油现象。",
    advice: "使用温和控油洁面，搭配含水杨酸成分的爽肤水，早晚护理。避免过度清洁，防止破坏皮脂膜平衡。",
  },
  {
    id: "sensitive",
    label: "敏感",
    area: "左脸颊",
    severity: "mild",
    btnLeft: 4,  btnTop: 51,
    anchorLeft: 35, anchorTop: 51,
    description: "左脸颊皮肤出现轻度潮红，角质层较薄，对外界刺激反应较强。",
    cause: "皮肤屏障受损，水分流失加速，外界环境变化（温度、护肤品成分）易引发轻微炎症反应。",
    advice: "选用无香精、无酒精的舒缓护肤品，含积雪草、神经酰胺成分可有效修复屏障，减少日常刺激。",
  },
  {
    id: "acne",
    label: "痘痘",
    area: "右脸颊",
    severity: "moderate",
    btnLeft: 84, btnTop: 45,
    anchorLeft: 63, anchorTop: 50,
    description: "右脸颊发现 3–5 处炎症性痘痘，伴随轻度红肿，属于 Ⅱ 级寻常痤疮。",
    cause: "毛囊皮脂腺炎症，与皮脂过多、痤疮丙酸杆菌增殖及毛囊堵塞密切相关，高糖高脂饮食可加重。",
    advice: "避免挤压，使用含苯甲酰过氧化物或水杨酸的祛痘产品，严格防晒。症状持续建议咨询皮肤科。",
  },
  {
    id: "pore",
    label: "毛孔",
    area: "鼻翼",
    severity: "mild",
    btnLeft: 84, btnTop: 63,
    anchorLeft: 51, anchorTop: 57,
    description: "鼻翼两侧毛孔较为明显，T区毛孔有轻度扩张，肤质偏粗糙。",
    cause: "皮脂分泌旺盛导致毛孔长期扩张，日晒使皮肤弹性下降，毛孔失去弹性后难以自然收缩。",
    advice: "使用含烟酰胺成分的精华缩小毛孔，定期温和去角质（每周 1–2 次），坚持防晒保持皮肤弹性。",
  },
  {
    id: "blackhead",
    label: "粉刺",
    area: "下颌",
    severity: "mild",
    btnLeft: 6,  btnTop: 73,
    anchorLeft: 44, anchorTop: 73,
    description: "下颌线附近可见少量闭口粉刺，皮肤表面有细小白头，局部触感不光滑。",
    cause: "毛囊口角化异常、皮脂淤积形成微粉刺，多见于下颌和下巴等激素敏感区域。",
    advice: "使用含视黄醇或果酸的护肤品促进角质代谢，温和清洁不过度，可配合定期清洁型面膜辅助疏通。",
  },
];

// ─── Radar Data ───────────────────────────────────────────────────────────────
const medicalData = [
  { subject: "痘疮", value: 62, fullMark: 100 },
  { subject: "出油", value: 70, fullMark: 100 },
  { subject: "敏感度", value: 55, fullMark: 100 },
  { subject: "暗沉", value: 68, fullMark: 100 },
  { subject: "皱纹", value: 50, fullMark: 100 },
];
const aestheticData = [
  { subject: "细腻", value: 65, fullMark: 100 },
  { subject: "控油", value: 72, fullMark: 100 },
  { subject: "水润", value: 66, fullMark: 100 },
  { subject: "白皙", value: 60, fullMark: 100 },
  { subject: "光泽", value: 74, fullMark: 100 },
];

// ─── Main Component ──────────────────────────────────────────────────────────
interface Props {
  onBack: () => void;
  onViewAdvice: () => void;
}

export function SkinReportPage({ onBack, onViewAdvice }: Props) {
  const [selected, setSelected] = useState<Problem | null>(null);

  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#E8F4F8" }}>
      {/* ── Header ── */}
      <div
        className="relative flex items-center justify-center"
        style={{ paddingTop: "52px", paddingBottom: "10px", paddingLeft: "20px", paddingRight: "20px" }}
      >
        <button
          onClick={onBack}
          className="absolute left-5 w-9 h-9 rounded-full flex items-center justify-center"
          style={{ backgroundColor: "rgba(255,255,255,0.72)", backdropFilter: "blur(8px)", border: "1px solid rgba(255,255,255,0.6)" }}
        >
          <ChevronLeft size={20} style={{ color: "#333333" }} />
        </button>
        <span style={{ fontSize: "20px", fontWeight: 600, color: "#333333", fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.04em" }}>肤质分析</span>
      </div>

      {/* ── Face section ── */}
      <div className="relative" style={{ flex: 1, minHeight: 0 }}>
        {/* Warm glow */}
        <div
          className="absolute pointer-events-none"
          style={{
            top: "50%", left: "50%",
            transform: "translate(-50%, -50%)",
            width: "72vw", height: "72vw",
            maxWidth: 300, maxHeight: 300,
            borderRadius: "50%",
            background: "radial-gradient(circle, rgba(242,196,179,0.52) 0%, rgba(242,210,200,0.15) 55%, transparent 100%)",
          }}
        />

        {/* Face image */}
        <div
          className="absolute"
          style={{
            top: "50%", left: "50%",
            transform: "translate(-50%, -50%)",
            width: "62%", maxWidth: 245,
            zIndex: 1,
          }}
        >
          <img src={faceImage} alt="面部分析" style={{ width: "100%", display: "block" }} />
        </div>

        {/* SVG overlay – connecting lines + face dots */}
        <svg
          className="absolute inset-0"
          style={{ width: "100%", height: "100%", pointerEvents: "none", overflow: "visible", zIndex: 2 }}
        >
          {problems.map((p) => {
            const halfBtn = 7; // approximate half-button-width as %
            const lineStartX = p.btnLeft < 50 ? p.btnLeft + halfBtn : p.btnLeft - halfBtn;
            return (
              <g key={p.id}>
                {/* Line */}
                <line
                  x1={`${lineStartX}%`} y1={`${p.btnTop}%`}
                  x2={`${p.anchorLeft}%`} y2={`${p.anchorTop}%`}
                  stroke="rgba(242,196,179,0.75)"
                  strokeWidth="1"
                  strokeDasharray="3.5,3"
                />
                {/* Dot on face */}
                <circle
                  cx={`${p.anchorLeft}%`} cy={`${p.anchorTop}%`}
                  r="4" fill="rgba(242,196,179,0.9)"
                />
                <circle
                  cx={`${p.anchorLeft}%`} cy={`${p.anchorTop}%`}
                  r="7" fill="none" stroke="rgba(242,196,179,0.45)" strokeWidth="1.2"
                />
              </g>
            );
          })}
        </svg>

        {/* Problem buttons */}
        {problems.map((p) => (
          <button
            key={p.id}
            onClick={() => setSelected(p)}
            className="absolute flex items-center gap-1 active:scale-95 transition-transform"
            style={{
              top: `${p.btnTop}%`,
              left: `${p.btnLeft}%`,
              transform: "translate(-50%, -50%)",
              backgroundColor: "rgba(255,255,255,0.88)",
              border: "1px solid rgba(242,196,179,0.65)",
              borderRadius: "20px",
              padding: "4px 11px",
              boxShadow: "0 2px 10px rgba(0,0,0,0.08)",
              backdropFilter: "blur(4px)",
              zIndex: 3,
              whiteSpace: "nowrap",
            }}
          >
            <span
              className="block w-1.5 h-1.5 rounded-full flex-shrink-0"
              style={{ backgroundColor: SEVERITY[p.severity].color }}
            />
            <span style={{ fontSize: "12px", fontWeight: 500, color: "#C4724A" }}>{p.label}</span>
          </button>
        ))}
      </div>

      {/* ── Bottom white card (我的空间 style) ── */}
      <div
        className="overflow-y-auto no-scrollbar"
        style={{
          backgroundColor: "#FFFFFF",
          borderRadius: "28px 28px 0 0",
          padding: "22px 20px 32px",
          minHeight: "44vh",
        }}
      >
        {/* Title */}
        <p style={{ fontSize: "18px", fontWeight: 500, color: "#333333", marginBottom: "6px" }}>
          皮肤状态评价
        </p>

        {/* Radar charts */}
        <div className="flex">
          <div className="flex-1 flex flex-col items-center">
            <p style={{ fontSize: "13px", fontWeight: 500, color: "#666666" }}>医学维度</p>
            <ResponsiveContainer width="100%" height={138}>
              <RadarChart data={medicalData} margin={{ top: 10, right: 20, bottom: 10, left: 20 }}>
                <PolarGrid stroke="#EEEEEE" />
                <PolarAngleAxis dataKey="subject" tick={{ fontSize: 10, fill: "#666666" }} />
                <Radar dataKey="value" stroke="#F2C4B3" fill="#F2C4B3" fillOpacity={0.38} strokeWidth={1.8} />
              </RadarChart>
            </ResponsiveContainer>
          </div>
          <div className="flex-1 flex flex-col items-center">
            <p style={{ fontSize: "13px", fontWeight: 500, color: "#666666" }}>美学维度</p>
            <ResponsiveContainer width="100%" height={138}>
              <RadarChart data={aestheticData} margin={{ top: 10, right: 20, bottom: 10, left: 20 }}>
                <PolarGrid stroke="#EEEEEE" />
                <PolarAngleAxis dataKey="subject" tick={{ fontSize: 10, fill: "#666666" }} />
                <Radar dataKey="value" stroke="#90C4A9" fill="#90C4A9" fillOpacity={0.38} strokeWidth={1.8} />
              </RadarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* ── Score – highlighted with brand color ── */}
        <div className="flex items-center justify-center" style={{ gap: "10px", marginBottom: "18px", marginTop: "2px" }}>
          <span style={{ fontSize: "16px", fontWeight: 500, color: "#333333" }}>综合评分</span>
          <motion.div
            initial={{ opacity: 0, scale: 0.7 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ delay: 0.35, type: "spring", stiffness: 200 }}
            className="flex items-baseline rounded-[14px] px-4 py-1.5"
            style={{ backgroundColor: "rgba(242,196,179,0.14)", gap: "2px" }}
          >
            <span style={{ fontSize: "38px", fontWeight: 700, color: "#F2C4B3", lineHeight: 1 }}>85</span>
            <span style={{ fontSize: "15px", fontWeight: 500, color: "#F2C4B3" }}>分</span>
          </motion.div>
        </div>

        {/* CTA */}
        <button
          onClick={onViewAdvice}
          className="w-full flex items-center justify-center rounded-[8px] active:scale-[0.98] transition-transform"
          style={{
            background: "#F3CFCB",
            color: "#2B2B2B",
            fontSize: "16px",
            fontWeight: 500,
            height: "44px",
            boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
            border: "none",
          }}
        >
          查看护肤建议
        </button>
      </div>

      {/* ── Problem Detail Popup (bottom sheet) ── */}
      <AnimatePresence>
        {selected && (
          <motion.div
            key="overlay"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 flex items-end justify-center"
            style={{ backgroundColor: "rgba(0,0,0,0.38)", zIndex: 50 }}
            onClick={() => setSelected(null)}
          >
            <motion.div
              key="sheet"
              initial={{ y: "100%" }}
              animate={{ y: 0 }}
              exit={{ y: "100%" }}
              transition={{ type: "spring", stiffness: 340, damping: 34 }}
              className="w-full bg-white"
              style={{ borderRadius: "24px 24px 0 0", padding: "0 0 40px" }}
              onClick={(e) => e.stopPropagation()}
            >
              {/* Drag handle */}
              <div className="flex justify-center pt-3 pb-1">
                <div className="w-10 h-1 rounded-full" style={{ backgroundColor: "#EEEEEE" }} />
              </div>

              <div style={{ padding: "16px 20px 0" }}>
                {/* Header row */}
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center gap-3">
                    <span style={{ fontSize: "20px", fontWeight: 600, color: "#333333" }}>
                      {selected.label}
                    </span>
                    {/* Severity badge */}
                    <span
                      className="rounded-full px-3 py-0.5"
                      style={{
                        fontSize: "12px",
                        fontWeight: 500,
                        color: SEVERITY[selected.severity].color,
                        backgroundColor: SEVERITY[selected.severity].bg,
                      }}
                    >
                      {SEVERITY[selected.severity].label}
                    </span>
                    {/* Area tag */}
                    <span
                      className="rounded-full px-2.5 py-0.5"
                      style={{ fontSize: "12px", fontWeight: 400, color: "#666666", backgroundColor: "#F4F4F4" }}
                    >
                      {selected.area}
                    </span>
                  </div>
                  <button
                    onClick={() => setSelected(null)}
                    className="w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0"
                    style={{ backgroundColor: "#F4F4F4" }}
                  >
                    <X size={15} style={{ color: "#666666" }} />
                  </button>
                </div>

                {/* Description */}
                <p
                  className="rounded-[12px] mb-3"
                  style={{
                    fontSize: "16px", fontWeight: 400, color: "#333333",
                    lineHeight: 1.65, padding: "12px 14px",
                    backgroundColor: "#FAFAFA", borderLeft: "3px solid #F2C4B3",
                  }}
                >
                  {selected.description}
                </p>

                {/* Cause */}
                <div
                  className="rounded-[12px] mb-3"
                  style={{ backgroundColor: "rgba(248,210,157,0.15)", padding: "12px 14px" }}
                >
                  <p style={{ fontSize: "13px", fontWeight: 500, color: "#C8880A", marginBottom: "5px" }}>
                    ⚠ 成因分析
                  </p>
                  <p style={{ fontSize: "14px", fontWeight: 400, color: "#666666", lineHeight: 1.6 }}>
                    {selected.cause}
                  </p>
                </div>

                {/* Advice */}
                <div
                  className="rounded-[12px] mb-5"
                  style={{ backgroundColor: "rgba(144,196,169,0.12)", padding: "12px 14px" }}
                >
                  <p style={{ fontSize: "13px", fontWeight: 500, color: "#4E9E78", marginBottom: "5px" }}>
                    ✓ 护肤建议
                  </p>
                  <p style={{ fontSize: "14px", fontWeight: 400, color: "#666666", lineHeight: 1.6 }}>
                    {selected.advice}
                  </p>
                </div>

                {/* Close button */}
                <button
                  onClick={() => setSelected(null)}
                  className="w-full flex items-center justify-center rounded-[8px] active:scale-[0.98] transition-transform"
                  style={{
                    height: "44px",
                    background: "#F3CFCB",
                    color: "#2B2B2B",
                    fontSize: "16px",
                    fontWeight: 500,
                    border: "none",
                    boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
                  }}
                >
                  知道了
                </button>
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}