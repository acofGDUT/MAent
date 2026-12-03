import svgPaths from "./svg-pvnwk75jsd";
import imgImgV30210095B7B5F744274Ff18B06Cd806706Dd2G1 from "figma:asset/cd86ab40dd10b228f17b0689bc42b6e0162a29b2.png";

function Aa() {
  return <div className="absolute h-[852.889px] left-0 top-0 w-[393.348px]" data-name="aa" />;
}

function Container() {
  return <div className="absolute left-[321.37px] size-[55.991px] top-[636.9px]" data-name="Container" />;
}

function Text() {
  return (
    <div className="absolute content-stretch flex h-[25.489px] items-start left-[171.17px] top-[13.99px] w-[50.988px]" data-name="Text">
      <p className="font-['Noto_Sans_SC:Bold',sans-serif] font-bold leading-[25.5px] relative shrink-0 text-[#2b2b2b] text-[17px] whitespace-nowrap">卧室镜</p>
    </div>
  );
}

function Icon() {
  return (
    <div className="flex-[1_0_0] h-[21.999px] min-h-px min-w-px relative" data-name="Icon">
      <div className="bg-clip-padding border-0 border-[transparent] border-solid overflow-clip relative rounded-[inherit] size-full">
        <div className="absolute bottom-1/4 left-[37.5%] right-[37.5%] top-1/4" data-name="Vector">
          <div className="absolute inset-[-8.33%_-16.67%]">
            <svg className="block size-full" fill="none" preserveAspectRatio="none" viewBox="0 0 7.33283 12.8325">
              <path d={svgPaths.p36a8bf00} id="Vector" stroke="var(--stroke-0, #2B2B2B)" strokeLinecap="round" strokeLinejoin="round" strokeWidth="1.83321" />
            </svg>
          </div>
        </div>
      </div>
    </div>
  );
}

function Button() {
  return (
    <div className="absolute content-stretch flex items-center left-[15.99px] size-[22px] top-[15.73px]" data-name="Button">
      <Icon />
    </div>
  );
}

function SubPageHeader() {
  return (
    <div className="absolute bg-[#fff6f4] border-[#f1e6e4] border-b-[0.636px] border-solid h-[54.111px] left-0 top-0 w-[393.348px]" data-name="SubPageHeader">
      <Text />
      <Button />
    </div>
  );
}

export default function SplashScreenAnimationDesignCopy() {
  return (
    <div className="bg-[#fff6f4] relative size-full" data-name="Splash Screen Animation Design (Copy)">
      <Aa />
      <Container />
      <SubPageHeader />
      <div className="absolute h-[789px] left-[85px] top-[69px] w-[308px]" data-name="img_v3_02100_95b7b5f7-4427-4ff1-8b06-cd806706dd2g 1">
        <div className="absolute inset-0 overflow-hidden pointer-events-none">
          <img alt="" className="absolute h-[127.12%] left-[-241.15%] max-w-none top-[-13.14%] w-[651.31%]" src={imgImgV30210095B7B5F744274Ff18B06Cd806706Dd2G1} />
        </div>
      </div>
    </div>
  );
}