import { useState } from "react";
import { motion, AnimatePresence } from "motion/react";
import {
  ArrowLeft,
  Battery,
  Clock,
  Sun,
  Thermometer,
  Volume2,
  Wifi,
  ChevronRight,
} from "lucide-react";
import imgMirror from "figma:asset/cd86ab40dd10b228f17b0689bc42b6e0162a29b2.png";

// ─── 金色四角装饰 ──────────────────────────────────────────────────────────
function CornerLineDecor() {
  return (
    <>
      {/* 左上 */}
      <div className="absolute left-0 top-0 h-[24px] w-[24px]">
        <div className="absolute left-0 top-0 h-[2px] w-full bg-gradient-to-r from-[#D4B06A] to-transparent" />
        <div className="absolute left-0 top-0 h-full w-[2px] bg-gradient-to-b from-[#D4B06A] to-transparent" />
      </div>
      {/* 右上 */}
      <div className="absolute right-0 top-0 h-[24px] w-[24px]">
        <div className="absolute right-0 top-0 h-[2px] w-full bg-gradient-to-l from-[#D4B06A] to-transparent" />
        <div className="absolute right-0 top-0 h-full w-[2px] bg-gradient-to-b from-[#D4B06A] to-transparent" />
      </div>
      {/* 左下 */}
      <div className="absolute bottom-0 left-0 h-[24px] w-[24px]">
        <div className="absolute bottom-0 left-0 h-[2px] w-full bg-gradient-to-r from-[#D4B06A] to-transparent" />
        <div className="absolute bottom-0 left-0 h-full w-[2px] bg-gradient-to-t from-[#D4B06A] to-transparent" />
      </div>
      {/* 右下 */}
      <div className="absolute bottom-0 right-0 h-[24px] w-[24px]">
        <div className="absolute bottom-0 right-0 h-[2px] w-full bg-gradient-to-l from-[#D4B06A] to-transparent" />
        <div className="absolute bottom-0 right-0 h-full w-[2px] bg-gradient-to-t from-[#D4B06A] to-transparent" />
      </div>
    </>
  );
}

// ─── 金色星星点缀 ──────────────────────────────────────────────────────────
function GoldSparkles() {
  return (
    <div className="pointer-events-none absolute inset-0">
      {[...Array(8)].map((_, i) => (
        <motion.div
          key={i}
          className="absolute size-1 rounded-full bg-[#D4B06A]"
          style={{
            left: `${15 + i * 12}%`,
            top: `${10 + (i % 3) * 30}%`,
          }}
          animate={{
            opacity: [0.2, 0.8, 0.2],
            scale: [0.8, 1.2, 0.8],
          }}
          transition={{
            duration: 2 + i * 0.3,
            repeat: Infinity,
            ease: "easeInOut",
          }}
        />
      ))}
    </div>
  );
}

// ─── 设备详情页面 ──────────────────────────────────────────────────────────
interface DeviceDetailPageProps {
  deviceName?: string;
  onBack: () => void;
}

export function DeviceDetailPage({ 
  deviceName = "卧室镜", 
  onBack 
}: DeviceDetailPageProps) {
  const [brightness, setBrightness] = useState(75);
  const [colorTemp, setColorTemp] = useState(4500);
  const [volume, setVolume] = useState(60);

  // 模拟设备数据
  const deviceData = {
    battery: 86,
    companionDays: 127,
    wifiName: "Home WiFi",
    wifiConnected: true,
  };

  return (
    <div className="flex h-full flex-col bg-[#FFF6F4]">
      {/* 顶部导航栏 */}
      <div className="relative z-10 flex h-[54px] items-center border-b border-[#F1E6E4] bg-[#FFF6F4] px-4">
        <button
          onClick={onBack}
          className="flex size-[44px] items-center justify-center rounded-full transition-colors hover:bg-[#F1E6E4]/50"
        >
          <ArrowLeft size={20} color="#2B2B2B" strokeWidth={2} />
        </button>
        <h1
          className="absolute left-1/2 -translate-x-1/2 text-[17px] font-bold leading-[25.5px] text-[#2B2B2B]"
          style={{ fontFamily: "'Noto Sans SC', sans-serif" }}
        >
          {deviceName}
        </h1>
      </div>

      {/* 主内容区域 */}
      <div className="relative flex-1 overflow-y-auto">
        {/* 金色星星点缀 */}
        <GoldSparkles />

        {/* 顶部信息卡片：电量和陪伴时长 */}
        <div className="px-4 pt-6">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5 }}
            className="relative mb-6 flex gap-3"
          >
            {/* 电量卡片 */}
            <div className="relative flex-1 overflow-hidden rounded-[16px] bg-white p-4 shadow-[0_2px_8px_rgba(0,0,0,0.06)]">
              <CornerLineDecor />
              <div className="flex items-center gap-3">
                <div className="flex size-[48px] items-center justify-center rounded-full bg-[#D4B06A]/10">
                  <Battery size={24} color="#D4B06A" strokeWidth={2} />
                </div>
                <div className="flex-1">
                  <div className="mb-1 text-[14px] text-[#999999]">魔力值</div>
                  <div className="text-[24px] font-semibold text-[#2B2B2B]">
                    {deviceData.battery}%
                  </div>
                </div>
              </div>
            </div>

            {/* 陪伴时长卡片 */}
            <div className="relative flex-1 overflow-hidden rounded-[16px] bg-white p-4 shadow-[0_2px_8px_rgba(0,0,0,0.06)]">
              <CornerLineDecor />
              <div className="flex items-center gap-3">
                <div className="flex size-[48px] items-center justify-center rounded-full bg-[#F3CFCB]/20">
                  <Clock size={24} color="#F3CFCB" strokeWidth={2} />
                </div>
                <div className="flex-1">
                  <div className="mb-1 text-[14px] text-[#999999]">陪伴时光</div>
                  <div className="text-[24px] font-semibold text-[#2B2B2B]">
                    {deviceData.companionDays}天
                  </div>
                </div>
              </div>
            </div>
          </motion.div>
        </div>

        {/* 镜子图片区域 */}
        <motion.div
          initial={{ opacity: 0, scale: 0.95 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ duration: 0.6, delay: 0.1 }}
          className="relative mx-auto mb-8 h-[420px] w-full max-w-[360px]"
        >
          <div className="absolute inset-0 overflow-hidden">
            <img
              alt="智能魔镜"
              className="absolute left-1/2 top-0 h-full w-auto max-w-none -translate-x-1/2"
              src={imgMirror}
            />
          </div>
        </motion.div>

        {/* 设置区域 */}
        <div className="px-4 pb-8">
          <motion.div
            initial={{ opacity: 0, y: 30 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.2 }}
            className="space-y-3"
          >
            {/* 亮度调节 */}
            <div className="relative overflow-hidden rounded-[16px] bg-white p-5 shadow-[0_2px_8px_rgba(0,0,0,0.06)]">
              <CornerLineDecor />
              <div className="mb-4 flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="flex size-[40px] items-center justify-center rounded-full bg-[#F8D29D]/20">
                    <Sun size={20} color="#F8D29D" strokeWidth={2} />
                  </div>
                  <div>
                    <div className="text-[16px] font-medium text-[#2B2B2B]">
                      亮度
                    </div>
                    <div className="text-[14px] text-[#999999]">
                      调节魔镜亮度
                    </div>
                  </div>
                </div>
                <div className="text-[18px] font-semibold text-[#6B4F3F]">
                  {brightness}%
                </div>
              </div>
              <div className="relative">
                <div className="absolute h-[6px] w-full rounded-[3px] bg-[#F1E6E4]" />
                <div
                  className="absolute h-[6px] rounded-[3px] bg-[#F3CFCB]"
                  style={{ width: `${brightness}%` }}
                />
                <input
                  type="range"
                  min="0"
                  max="100"
                  value={brightness}
                  onChange={(e) => setBrightness(Number(e.target.value))}
                  className="slider-gold relative w-full"
                />
              </div>
            </div>

            {/* 色温调节 */}
            <div className="relative overflow-hidden rounded-[16px] bg-white p-5 shadow-[0_2px_8px_rgba(0,0,0,0.06)]">
              <CornerLineDecor />
              <div className="mb-4 flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="flex size-[40px] items-center justify-center rounded-full bg-[#90C4A9]/20">
                    <Thermometer size={20} color="#90C4A9" strokeWidth={2} />
                  </div>
                  <div>
                    <div className="text-[16px] font-medium text-[#2B2B2B]">
                      色温
                    </div>
                    <div className="text-[14px] text-[#999999]">
                      调节光线色温
                    </div>
                  </div>
                </div>
                <div className="text-[18px] font-semibold text-[#6B4F3F]">
                  {colorTemp}K
                </div>
              </div>
              <div className="relative">
                <div className="absolute h-[6px] w-full rounded-[3px] bg-[#F1E6E4]" />
                <div
                  className="absolute h-[6px] rounded-[3px] bg-[#F3CFCB]"
                  style={{ width: `${((colorTemp - 2700) / (6500 - 2700)) * 100}%` }}
                />
                <input
                  type="range"
                  min="2700"
                  max="6500"
                  value={colorTemp}
                  onChange={(e) => setColorTemp(Number(e.target.value))}
                  className="slider-gold relative w-full"
                />
              </div>
            </div>

            {/* 音量调节 */}
            <div className="relative overflow-hidden rounded-[16px] bg-white p-5 shadow-[0_2px_8px_rgba(0,0,0,0.06)]">
              <CornerLineDecor />
              <div className="mb-4 flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="flex size-[40px] items-center justify-center rounded-full bg-[#7CBFD4]/20">
                    <Volume2 size={20} color="#7CBFD4" strokeWidth={2} />
                  </div>
                  <div>
                    <div className="text-[16px] font-medium text-[#2B2B2B]">
                      音量
                    </div>
                    <div className="text-[14px] text-[#999999]">
                      调节语音音量
                    </div>
                  </div>
                </div>
                <div className="text-[18px] font-semibold text-[#6B4F3F]">
                  {volume}%
                </div>
              </div>
              <div className="relative">
                <div className="absolute h-[6px] w-full rounded-[3px] bg-[#F1E6E4]" />
                <div
                  className="absolute h-[6px] rounded-[3px] bg-[#F3CFCB]"
                  style={{ width: `${volume}%` }}
                />
                <input
                  type="range"
                  min="0"
                  max="100"
                  value={volume}
                  onChange={(e) => setVolume(Number(e.target.value))}
                  className="slider-gold relative w-full"
                />
              </div>
            </div>

            {/* WiFi 切换 */}
            <button
              className="relative w-full overflow-hidden rounded-[16px] bg-white p-5 text-left shadow-[0_2px_8px_rgba(0,0,0,0.06)] transition-all active:scale-[0.98]"
            >
              <CornerLineDecor />
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="flex size-[40px] items-center justify-center rounded-full bg-[#F3CFCB]/20">
                    <Wifi size={20} color="#F3CFCB" strokeWidth={2} />
                  </div>
                  <div>
                    <div className="text-[16px] font-medium text-[#2B2B2B]">
                      WiFi 设置
                    </div>
                    <div className="text-[14px] text-[#999999]">
                      {deviceData.wifiConnected
                        ? `已连接：${deviceData.wifiName}`
                        : "未连接"}
                    </div>
                  </div>
                </div>
                <ChevronRight size={20} color="#CCCCCC" strokeWidth={2} />
              </div>
            </button>
          </motion.div>
        </div>
      </div>

      {/* 添加滑块样式 */}
      <style>{`
        .slider-gold {
          -webkit-appearance: none;
          appearance: none;
          height: 6px;
          border-radius: 3px;
          background: transparent;
          outline: none;
        }

        .slider-gold::-webkit-slider-thumb {
          -webkit-appearance: none;
          appearance: none;
          width: 20px;
          height: 20px;
          border-radius: 50%;
          background: #FFFFFF;
          border: 2px solid #D4B06A;
          box-shadow: 0 2px 6px rgba(212, 176, 106, 0.3);
          cursor: pointer;
        }

        .slider-gold::-moz-range-thumb {
          width: 20px;
          height: 20px;
          border-radius: 50%;
          background: #FFFFFF;
          border: 2px solid #D4B06A;
          box-shadow: 0 2px 6px rgba(212, 176, 106, 0.3);
          cursor: pointer;
        }
      `}</style>
    </div>
  );
}