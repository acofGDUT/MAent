function Group() {
  return (
    <div className="absolute contents left-[52px] top-[244px]">
      <div className="absolute border-2 border-[#ebeff2] border-solid h-[88px] left-[52px] rounded-[44px] top-[244px] w-[246px]" />
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Medium',sans-serif] leading-[40px] left-[175px] not-italic text-[#2a2f3d] text-[32px] text-center top-[268px] whitespace-nowrap">拒绝</p>
    </div>
  );
}

function Group1() {
  return (
    <div className="absolute contents left-[322px] top-[244px]">
      <div className="absolute h-[88px] left-[322px] rounded-[100px] top-[244px] w-[246px]" style={{ backgroundImage: "linear-gradient(265.42deg, rgb(248, 161, 177) 0%, rgb(234, 128, 148) 100%)" }} />
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Bold',sans-serif] leading-[40px] left-[445px] not-italic text-[32px] text-center text-white top-[268px] whitespace-nowrap">同意</p>
    </div>
  );
}

function Group2() {
  return (
    <div className="absolute contents left-[52px] top-[244px]">
      <Group />
      <Group1 />
    </div>
  );
}

export default function Group3() {
  return (
    <div className="relative size-full">
      <div className="absolute bg-white h-[380px] left-0 rounded-[24px] top-0 w-[620px]" />
      <p className="-translate-x-1/2 absolute font-['PingFang_SC:Bold',sans-serif] leading-[44px] left-[310px] not-italic text-[#2a2f3d] text-[36px] text-center top-[48px] whitespace-nowrap">温馨提示</p>
      <p className="absolute font-['PingFang_SC:Regular',sans-serif] leading-[40px] left-[32px] not-italic text-[#4e5466] text-[28px] top-[124px] tracking-[0.5px] w-[556px]">魔镜需要使用你的相机权限，以提供拍摄和分析服务</p>
      <Group2 />
    </div>
  );
}