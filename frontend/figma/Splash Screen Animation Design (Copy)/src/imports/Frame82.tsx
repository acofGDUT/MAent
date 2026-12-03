import svgPaths from "./svg-snhcn6a3il";
import imgImage34 from "figma:asset/169e4f64c8581ec8e9a2a124ec0b5880a4449462.png";
import imgImage32 from "figma:asset/592b137e65c4e64481315a5e3d196128142f41ff.png";
import { imgImage36 } from "./svg-eq7rz";

function Group() {
  return (
    <div className="absolute left-[60px] size-[32px] top-[92px]">
      <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 32 32">
        <g id="Group 35">
          <g id="Rectangle 59" />
          <path d={svgPaths.p39e4680} id="Vector 16" stroke="var(--stroke-0, white)" strokeLinecap="round" strokeWidth="4" />
          <path d={svgPaths.p23b87080} id="Vector 17" stroke="var(--stroke-0, white)" strokeLinecap="round" strokeWidth="4" />
        </g>
      </svg>
    </div>
  );
}

function Component() {
  return (
    <div className="absolute contents left-[60px] top-[92px]" data-name="关闭按钮">
      <Group />
    </div>
  );
}

function Group2() {
  return (
    <div className="absolute left-[311px] size-[132px] top-[1341px]">
      <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 132 132">
        <g id="Group 83">
          <circle cx="66" cy="66" fill="var(--fill-0, white)" id="Ellipse 21" r="55" />
          <circle cx="66" cy="66" id="Ellipse 22" r="63.5" stroke="var(--stroke-0, white)" strokeWidth="5" />
        </g>
      </svg>
    </div>
  );
}

function MaskGroup() {
  return (
    <div className="absolute contents left-[88px] top-[1373px]" data-name="Mask group">
      <div className="absolute h-[242px] left-[35px] mask-alpha mask-intersect mask-no-clip mask-no-repeat mask-position-[53px_36px] mask-size-[80px_80px] top-[1337px] w-[178px]" data-name="image 36" style={{ maskImage: `url('${imgImage36}')` }}>
        <img alt="" className="absolute inset-0 max-w-none object-cover pointer-events-none size-full" src={imgImage34} />
      </div>
    </div>
  );
}

function Frame() {
  return (
    <div className="absolute left-[606px] size-[52px] top-[1381px]" data-name="Frame">
      <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 52 52">
        <g id="Frame">
          <path d={svgPaths.p7d58800} fill="var(--fill-0, white)" id="Vector" />
        </g>
      </svg>
    </div>
  );
}

function Group1() {
  return (
    <div className="absolute contents left-[592px] top-[1367px]">
      <div className="absolute border-3 border-solid border-white left-[592px] rounded-[100px] size-[80px] top-[1367px]" />
      <Frame />
    </div>
  );
}

export default function Frame1() {
  return (
    <div className="bg-white relative size-full">
      <div className="absolute h-[1770px] left-[-276px] top-[328px] w-[1306px]" data-name="image 34">
        <img alt="" className="absolute inset-0 max-w-none object-cover pointer-events-none size-full" src={imgImage34} />
      </div>
      <div className="absolute bg-[#a3a49e] h-[368px] left-[2px] top-0 w-[752px]" />
      <div className="absolute h-[2216px] left-[-454px] top-[328px] w-[1662px]" data-name="image 32">
        <img alt="" className="absolute inset-0 max-w-none object-cover pointer-events-none size-full" src={imgImage32} />
      </div>
      <div className="absolute flex h-[2216px] items-center justify-center left-[-454px] top-[-1888px] w-[1662px]">
        <div className="-scale-y-100 flex-none">
          <div className="h-[2216px] relative w-[1662px]" data-name="image 33">
            <img alt="" className="absolute inset-0 max-w-none object-cover pointer-events-none size-full" src={imgImage32} />
          </div>
        </div>
      </div>
      <div className="absolute h-[1623px] left-0 top-0 w-[754px]" data-name="Subtract">
        <svg className="absolute block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 754 1623">
          <path d={svgPaths.p398c5100} data-figma-bg-blur-radius="20" fill="var(--fill-0, black)" fillOpacity="0.72" id="Subtract" />
          <defs>
            <clipPath id="bgblur_0_2177_131_clip_path" transform="translate(20 20)">
              <path d={svgPaths.p398c5100} />
            </clipPath>
          </defs>
        </svg>
      </div>
      <div className="absolute h-[660px] left-[120px] top-[385.74px] w-[514.412px]" data-name="Union">
        <div className="absolute inset-[-0.3%_-0.39%]">
          <svg className="block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 518.412 664">
            <path d={svgPaths.ped2a600} fill="var(--stroke-0, white)" id="Union" />
          </svg>
        </div>
      </div>
      <p className="-translate-x-1/2 absolute font-['Roboto:Regular','Noto_Sans_JP:Regular','Noto_Sans_SC:Regular',sans-serif] font-normal leading-[32px] left-[383.5px] opacity-64 text-[24px] text-center text-white top-[292px] tracking-[-0.3px] whitespace-nowrap" style={{ fontVariationSettings: "'wdth' 100" }}>
        露出全脸，保证光线充足柔和
      </p>
      <p className="-translate-x-1/2 absolute font-['Roboto:Medium','Noto_Sans_SC:Medium','Noto_Sans_JP:Medium',sans-serif] font-medium leading-[normal] left-[383.5px] text-[36px] text-center text-white top-[234px] tracking-[-0.3px] whitespace-nowrap" style={{ fontVariationSettings: "'wdth' 100" }}>
        请保持正面人脸在识别圈中
      </p>
      <Component />
      <Group2 />
      <MaskGroup />
      <Group1 />
    </div>
  );
}