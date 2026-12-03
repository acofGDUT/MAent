import { useState } from "react";
import { ChevronLeft, BookOpen, TrendingUp, Sparkles, ChevronRight } from "lucide-react";
import { motion } from "motion/react";

interface Props {
  onBack: () => void;
}

// ── Mock data ──────────────────────────────────────────────────────────────────
const weeklyScores = [
  { id: "w1", week: "5/1",  score: 62 },
  { id: "w2", week: "5/8",  score: 66 },
  { id: "w3", week: "5/15", score: 71 },
  { id: "w4", week: "5/22", score: 68 },
  { id: "w5", week: "5/29", score: 75 },
];

const zoneData = [
  { zone: "T区控油",  last: 55, curr: 68 },
  { zone: "脸颊水润", last: 70, curr: 78 },
  { zone: "毛孔细腻", last: 48, curr: 60 },
  { zone: "光泽度",   last: 60, curr: 74 },
  { zone: "肤色均匀", last: 65, curr: 72 },
];

const aiInsights = [
  {
    id: 1,
    text: "这个月你的皮肤光泽度提升了 +14 分，是不是睡眠质量变好了呀～保持下去效果会更棒！",
    delay: 0,
  },
  {
    id: 2,
    text: "T 区控油改善明显，你可能在 5 月中旬开始坚持用了控油洁面。继续使用烟酰胺爽肤水会进一步巩固效果哦。",
    delay: 0.12,
  },
  {
    id: 3,
    text: "毛孔细腻度进步最大（+12 分）。建议下个月每周保持 1-2 次清洁泥膜，配合下月专属护肤计划效果更佳💪",
    delay: 0.24,
  },
];

const highlights = [
  { label: "本月检测", value: "7次",   sub: "解锁日记条件" },
  { label: "综合进步", value: "+13分", sub: "vs 上月" },
  { label: "最大亮点", value: "光泽度", sub: "+14分" },
];

// ── Component ──────────────────────────────────────────────────────────────────
export function SkinDiaryPage({ onBack }: Props) {
  return (
    <div className="relative w-full h-full bg-[#E8F4F8] flex flex-col items-center overflow-hidden">
      
      {/* ── Header with Back Button ── */}
      <div className="relative z-20 w-full bg-[#F2C4B3] pt-12 pb-6 flex items-center justify-center shadow-lg">
        {/* Back Button */}
        <button
          onClick={onBack}
          className="absolute left-5 w-10 h-10 rounded-full bg-white/20 backdrop-blur-md border border-white/40 flex items-center justify-center text-white active:scale-95 transition-transform hover:bg-white/30"
        >
          <ChevronLeft size={22} />
        </button>
        
        {/* Title */}
        <h1 className="text-white text-xl font-semibold" style={{ fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.06em" }}>肌肤日记</h1>
      </div>

      {/* ── Scrollable Content ── */}
      <div className="flex-1 w-full max-w-md relative flex justify-center overflow-hidden">
         <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, ease: "easeOut" }}
            className="w-[92%] h-full bg-white relative shadow-[0_8px_30px_rgba(0,0,0,0.06)] flex flex-col"
            style={{
                borderBottomLeftRadius: 12,
                borderBottomRightRadius: 12,
            }}
         >
            {/* Paper Top Shadow (Depth) */}
            <div className="absolute top-0 left-0 right-0 h-4 bg-gradient-to-b from-black/5 to-transparent z-10 pointer-events-none" />

            {/* Content Container - Scrollable */}
            <div className="flex-1 overflow-y-auto no-scrollbar px-5 py-6 pb-24">
                
                {/* 1. Paper Header */}
                <div className="text-center mb-8 border-b-2 border-dashed border-[#F2C4B3]/30 pb-6">
                     <div className="inline-flex items-center justify-center gap-2 mb-2">
                        <BookOpen size={20} className="text-[#F2C4B3]" />
                        <h1 className="text-[20px] font-semibold text-[#333]" style={{ fontFamily: "'Noto Serif SC', serif", letterSpacing: "0.04em" }}>五月 · 肌肤日记</h1>
                     </div>
                     <p className="text-[12px] text-[#999] font-mono tracking-wider">2025.05.01 — 2025.05.31</p>
                </div>

                {/* 2. Unlock Banner */}
                <motion.div
                  initial={{ opacity: 0, scale: 0.95 }}
                  animate={{ opacity: 1, scale: 1 }}
                  transition={{ delay: 1.5 }}
                  className="rounded-[12px] mb-6 overflow-hidden relative"
                  style={{
                    background: "linear-gradient(135deg, #F2C4B3 0%, #E8A090 100%)",
                    padding: "16px",
                    boxShadow: "0 4px 12px rgba(242,196,179,0.3)",
                  }}
                >
                  <div className="absolute top-[-10px] right-[-10px] w-20 h-20 bg-white/10 rounded-full blur-xl" />
                  
                  <div className="flex items-start gap-3 relative z-10">
                    <div className="w-10 h-10 rounded-full bg-white/20 flex items-center justify-center flex-shrink-0 backdrop-blur-sm">
                      <span className="text-lg">🎉</span>
                    </div>
                    <div>
                      <p className="text-[16px] font-semibold text-white mb-1">本月日记已解锁</p>
                      <p className="text-[12px] text-white/90 leading-relaxed">
                        累计完成 <span className="font-bold">7 次</span> 检测，深度复盘已生成
                      </p>
                    </div>
                  </div>
                </motion.div>

                {/* 3. Highlight Stats */}
                <div className="flex gap-3 mb-8">
                  {highlights.map((h, i) => (
                    <motion.div
                      key={h.label}
                      initial={{ opacity: 0, y: 10 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ delay: 1.8 + i * 0.1 }}
                      className="flex-1 rounded-[12px] bg-[#F8F8F8] border border-[#EEEEEE] flex flex-col items-center justify-center py-3"
                    >
                      <span className="text-[18px] font-bold text-[#F2C4B3]">{h.value}</span>
                      <span className="text-[11px] font-medium text-[#333] mt-1">{h.label}</span>
                      <span className="text-[10px] text-[#999] mt-0.5 transform scale-90 origin-center">{h.sub}</span>
                    </motion.div>
                  ))}
                </div>

                {/* 4. Score Trend Chart */}
                <Section title="月度综合趋势" icon={<TrendingUp size={16} />} delay={2.1}>
                  <p className="text-[12px] text-[#666] mb-4 leading-relaxed">
                    综合得分稳步提升至 <span className="text-[#F2C4B3] font-bold">75分</span>，相比上月进步显著。
                  </p>
                  <div className="h-[140px] w-full relative px-2">
                    {/* Custom Line Chart */}
                    <svg width="100%" height="140" viewBox="0 0 300 140" preserveAspectRatio="none" className="overflow-visible">
                      <defs>
                        <linearGradient id="customLineGrad" x1="0%" y1="0%" x2="100%" y2="0%">
                          <stop offset="0%" style={{ stopColor: "#F2C4B3", stopOpacity: 1 }} />
                          <stop offset="100%" style={{ stopColor: "#E8A090", stopOpacity: 1 }} />
                        </linearGradient>
                      </defs>
                      
                      {/* Y-axis labels */}
                      <text x="5" y="15" fontSize="10" fill="#999">80</text>
                      <text x="5" y="50" fontSize="10" fill="#999">70</text>
                      <text x="5" y="85" fontSize="10" fill="#999">60</text>
                      <text x="5" y="120" fontSize="10" fill="#999">50</text>
                      
                      {/* Line path */}
                      <polyline
                        points="40,90 90,70 140,35 190,55 240,10"
                        fill="none"
                        stroke="url(#customLineGrad)"
                        strokeWidth="3"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                      />
                      
                      {/* Data points */}
                      <circle cx="40" cy="90" r="4" fill="#F2C4B3" stroke="#fff" strokeWidth="2" />
                      <circle cx="90" cy="70" r="4" fill="#F2C4B3" stroke="#fff" strokeWidth="2" />
                      <circle cx="140" cy="35" r="4" fill="#F2C4B3" stroke="#fff" strokeWidth="2" />
                      <circle cx="190" cy="55" r="4" fill="#F2C4B3" stroke="#fff" strokeWidth="2" />
                      <circle cx="240" cy="10" r="4" fill="#F2C4B3" stroke="#fff" strokeWidth="2" />
                      
                      {/* X-axis labels */}
                      <text x="35" y="135" fontSize="10" fill="#999" textAnchor="middle">5/1</text>
                      <text x="90" y="135" fontSize="10" fill="#999" textAnchor="middle">5/8</text>
                      <text x="140" y="135" fontSize="10" fill="#999" textAnchor="middle">5/15</text>
                      <text x="190" y="135" fontSize="10" fill="#999" textAnchor="middle">5/22</text>
                      <text x="240" y="135" fontSize="10" fill="#999" textAnchor="middle">5/29</text>
                    </svg>
                  </div>
                </Section>

                {/* 5. Zone Comparison */}
                <Section title="分区变化对比" icon={<span className="text-sm">🗺️</span>} delay={2.3}>
                   <div className="space-y-4">
                      {zoneData.map((z) => (
                        <div key={z.zone}>
                          <div className="flex justify-between items-center mb-1.5">
                            <span className="text-[13px] font-medium text-[#333]">{z.zone}</span>
                            <span className="text-[11px] font-bold text-[#F2C4B3] bg-[#F2C4B3]/10 px-2 py-0.5 rounded-full">
                                +{z.curr - z.last}
                            </span>
                          </div>
                          <div className="h-2 w-full bg-[#eee] rounded-full overflow-hidden flex relative">
                             <div 
                                className="h-full bg-[#ddd] absolute left-0 top-0 rounded-full" 
                                style={{ width: `${z.last}%` }} 
                             />
                             <motion.div
                                initial={{ width: 0 }}
                                whileInView={{ width: `${z.curr}%` }}
                                viewport={{ once: true }}
                                transition={{ duration: 1, ease: "easeOut" }}
                                className="h-full absolute left-0 top-0 rounded-full bg-gradient-to-r from-[#F2C4B3] to-[#E8A090]"
                             />
                          </div>
                          <div className="flex justify-between mt-1 text-[10px] text-[#999]">
                             <span>上月: {z.last}</span>
                             <span className="text-[#F2C4B3] font-medium">本月: {z.curr}</span>
                          </div>
                        </div>
                      ))}
                   </div>
                </Section>

                {/* 6. AI Insights */}
                <Section title="AI 护肤建议" icon={<Sparkles size={16} />} delay={2.5}>
                    <div className="space-y-3">
                        {aiInsights.map((insight) => (
                            <div key={insight.id} className="flex gap-3 items-start p-3 bg-[#F8F8F8] rounded-[8px]">
                                <div className="w-1.5 h-1.5 mt-1.5 rounded-full bg-[#F2C4B3] flex-shrink-0" />
                                <p className="text-[12px] text-[#555] leading-relaxed text-justify">
                                    {insight.text}
                                </p>
                            </div>
                        ))}
                    </div>
                </Section>

                {/* 7. Next Month Plan */}
                <motion.div
                    initial={{ opacity: 0, y: 10 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ delay: 2.7 }}
                    className="mt-6 border border-[#F2C4B3] bg-[#FFFBF9] rounded-[12px] p-4 flex items-center justify-between"
                >
                    <div className="flex items-center gap-3">
                         <div className="w-10 h-10 rounded-[10px] bg-[#F2C4B3]/15 flex items-center justify-center text-xl">
                            📅
                         </div>
                         <div>
                            <p className="text-[14px] font-semibold text-[#333]">下月计划</p>
                            <p className="text-[11px] text-[#F2C4B3] font-medium">再完成 3 次检测解锁</p>
                         </div>
                    </div>
                    <ChevronRight size={18} className="text-[#F2C4B3]" />
                </motion.div>

                {/* Footer / End of Receipt */}
                <div className="mt-8 flex flex-col items-center gap-2 opacity-40 pb-4">
                    <div className="text-[10px] font-mono tracking-[4px] text-[#333] uppercase">*** End of Report ***</div>
                    <div className="w-8 h-8 rounded-full border border-black/20 flex items-center justify-center">
                        <div className="w-1 h-1 bg-black/20 rounded-full" />
                    </div>
                </div>

            </div>
         </motion.div>
      </div>
    </div>
  );
}

// ── Helper Component ───────────────────────────────────────────────────────────
function Section({
  title,
  icon,
  children,
  delay = 0,
}: {
  title: string;
  icon: React.ReactNode;
  children: React.ReactNode;
  delay?: number;
}) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ delay }}
      className="mb-8"
    >
      <div className="flex items-center gap-2 mb-3">
        <span className="text-[#F2C4B3]">{icon}</span>
        <span className="text-[16px] font-semibold text-[#333]">{title}</span>
      </div>
      <div className="bg-white rounded-[12px] border border-[#EEEEEE] p-4 shadow-[0_2px_8px_rgba(0,0,0,0.02)]">
        {children}
      </div>
    </motion.div>
  );
}