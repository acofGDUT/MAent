import svgPaths from "./svg-81aosl60aw";

function Battery() {
  return (
    <div className="absolute h-[22.667px] left-[662.67px] top-[30.67px] w-[48.656px]" data-name="Battery">
      <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 48.6561 22.6667">
        <g id="Battery">
          <rect height="20.6667" id="Border" opacity="0.35" rx="4.33333" stroke="var(--stroke-0, white)" strokeWidth="2" width="42" x="1" y="1" />
          <path d={svgPaths.pd6c7d00} fill="var(--fill-0, white)" id="Cap" opacity="0.4" />
          <rect fill="var(--fill-0, white)" height="14.6667" id="Capacity" rx="2.66667" width="36" x="4" y="4" />
        </g>
      </svg>
    </div>
  );
}

function IOs1() {
  return (
    <div className="absolute contents left-0 top-0" data-name="iOS/状态栏">
      <div className="absolute backdrop-blur-[5px] bg-[rgba(255,255,255,0)] h-[88px] left-0 top-0 w-[750px]" />
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Medium',sans-serif] leading-[normal] left-[83px] not-italic text-[30px] text-center text-white top-[24px] tracking-[-0.6px] whitespace-nowrap">23:21</p>
      <Battery />
      <div className="absolute h-[21.999px] left-[622px] top-[30.66px] w-[30.667px]" data-name="Wifi">
        <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 30.667 21.9991">
          <path d={svgPaths.p5fa3980} fill="var(--fill-0, white)" id="Wifi" />
        </svg>
      </div>
      <div className="absolute h-[21.334px] left-[578px] top-[31.33px] w-[34px]" data-name="Cellular Connection">
        <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 34 21.334">
          <path d={svgPaths.pa3e0100} fill="var(--fill-0, white)" id="Cellular Connection" />
        </svg>
      </div>
    </div>
  );
}

function IOs() {
  return (
    <div className="absolute contents left-0 top-0" data-name="//iOS-状态栏">
      <IOs1 />
    </div>
  );
}

function Component1() {
  return (
    <div className="absolute contents left-0 top-0" data-name="//顶部">
      <IOs />
    </div>
  );
}

function Component2() {
  return (
    <div className="absolute contents left-0 top-[88px]" data-name="//二级导航">
      <div className="absolute bg-[rgba(255,255,255,0)] h-[88px] left-0 top-[88px] w-[750px]" data-name="bg" />
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Medium',sans-serif] leading-[42px] left-[375px] not-italic text-[34px] text-center text-white top-[112px] whitespace-nowrap">扫一扫</p>
      <div className="absolute h-[34px] left-[32px] top-[115px] w-[18px]" data-name="图标颜色">
        <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 18 34">
          <path clipRule="evenodd" d={svgPaths.p32ab0f80} fill="var(--fill-0, white)" fillRule="evenodd" id="å¾æ é¢è²" />
        </svg>
      </div>
    </div>
  );
}

function Group() {
  return (
    <div className="absolute contents left-[104px] top-[1168px]">
      <div className="absolute bg-[rgba(217,217,217,0.24)] h-[292px] left-[104px] top-[1168px] w-[542px]" />
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Semibold',sans-serif] leading-[42px] left-[358px] not-italic text-[36px] text-[rgba(255,255,255,0.29)] text-center top-[1293px] whitespace-nowrap">镜子二维码示意图</p>
    </div>
  );
}

export default function Component() {
  return (
    <div className="bg-[#040202] relative size-full" data-name="绑定">
      <div className="absolute bg-gradient-to-b from-[15.226%] from-[rgba(248,161,177,0)] h-[486px] left-[104px] to-[rgba(234,128,148,0.64)] top-[352px] w-[542px]" />
      <Component1 />
      <Component2 />
      <div className="absolute left-[104px] size-[52px] top-[352px]" data-name="Union">
        <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
          <path d="M52 0V10H10V52H0V0H52Z" fill="var(--fill-0, #EA8094)" id="Union" />
        </svg>
      </div>
      <div className="absolute flex items-center justify-center left-[594px] size-[52px] top-[352px]">
        <div className="-scale-y-100 flex-none rotate-180">
          <div className="relative size-[52px]" data-name="Union">
            <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
              <path d="M52 0V10H10V52H0V0H52Z" fill="var(--fill-0, #EA8094)" id="Union" />
            </svg>
          </div>
        </div>
      </div>
      <div className="absolute flex items-center justify-center left-[594px] size-[52px] top-[844px]">
        <div className="flex-none rotate-180">
          <div className="relative size-[52px]" data-name="Union">
            <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
              <path d="M52 0V10H10V52H0V0H52Z" fill="var(--fill-0, #EA8094)" id="Union" />
            </svg>
          </div>
        </div>
      </div>
      <div className="absolute flex items-center justify-center left-[104px] size-[52px] top-[844px]">
        <div className="-scale-y-100 flex-none">
          <div className="relative size-[52px]" data-name="Union">
            <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
              <path d="M52 0V10H10V52H0V0H52Z" fill="var(--fill-0, #EA8094)" id="Union" />
            </svg>
          </div>
        </div>
      </div>
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Regular',sans-serif] leading-[normal] left-[380px] not-italic text-[28px] text-center text-white top-[932px] w-[448px]">扫描镜子底部二维码，绑定设备</p>
      <div className="absolute bg-[#ea8094] h-[6px] left-[104px] top-[832px] w-[542px]" />
      <Group />
    </div>
  );
}