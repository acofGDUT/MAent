import { ChevronLeft } from "lucide-react";
import { motion } from "motion/react";
import card1 from "figma:asset/f0dca347b381ae4c914c48543103fd595895b5c1.png";
import card2 from "figma:asset/e8a82428af464c9709282b619ba2f6969d3dbcb4.png";

interface Props {
  onBack: () => void;
}

export function SkincareAdvicePage({ onBack }: Props) {
  return (
    <div className="flex flex-col h-screen font-sans" style={{ backgroundColor: "#E8F4F8" }}>
      {/* ── Header ── */}
      <div
        className="relative flex items-center justify-center"
        style={{ paddingTop: "52px", paddingBottom: "12px", paddingLeft: "20px", paddingRight: "20px" }}
      >
        <button
          onClick={onBack}
          className="absolute left-5 w-9 h-9 rounded-full flex items-center justify-center"
          style={{
            backgroundColor: "rgba(255,255,255,0.72)",
            backdropFilter: "blur(8px)",
            border: "1px solid rgba(255,255,255,0.6)",
          }}
        >
          <ChevronLeft size={20} style={{ color: "#333333" }} />
        </button>
        <span style={{ fontSize: "20px", fontWeight: 600, color: "#333333" }}>护肤建议</span>
      </div>

      {/* ── Scrollable content ── */}
      <div className="flex-1 overflow-y-auto no-scrollbar" style={{ padding: "8px 16px 28px" }}>
        <div className="flex flex-col gap-4">
          {/* Card 1: 护肤成分推荐 + 护肤手法建议 */}
          <div
            className="w-full rounded-[16px] overflow-hidden"
            style={{ boxShadow: "0 2px 12px rgba(0,0,0,0.07)" }}
          >
            <img
              src={card1}
              alt="护肤成分推荐与护肤手法建议"
              className="w-full block"
              style={{ objectFit: "contain" }}
            />
          </div>

          {/* Card 2: 健康饮食指南 + 作息调整小贴士 */}
          <div
            className="w-full rounded-[16px] overflow-hidden"
            style={{ boxShadow: "0 2px 12px rgba(0,0,0,0.07)" }}
          >
            <img
              src={card2}
              alt="健康饮食指南与作息调整小贴士"
              className="w-full block"
              style={{ objectFit: "contain" }}
            />
          </div>
        </div>

        {/* Save button */}
        <motion.button
          whileTap={{ scale: 0.98 }}
          className="w-full flex items-center justify-center rounded-[8px]"
          style={{
            marginTop: "20px",
            background: "#F3CFCB",
            color: "#2B2B2B",
            fontSize: "16px",
            fontWeight: 500,
            height: "44px",
            boxShadow: "0 0 12px rgba(212,176,106,0.3), inset 0 0 0 1.5px rgba(212,176,106,0.25)",
            border: "none",
          }}
        >
          保存方案
        </motion.button>
      </div>
    </div>
  );
}