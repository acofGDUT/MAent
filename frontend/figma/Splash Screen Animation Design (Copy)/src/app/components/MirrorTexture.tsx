export function MirrorTexture() {
  return (
    <div
      style={{
        position: "absolute",
        inset: 0,
        pointerEvents: "none",
        zIndex: 0,
        overflow: "hidden",
      }}
    >
      {/* Subtle radial gradient overlay for mirror effect */}
      <div
        style={{
          position: "absolute",
          inset: 0,
          background: `
            radial-gradient(ellipse at 50% 30%, rgba(255,255,255,0.4) 0%, transparent 50%),
            radial-gradient(ellipse at 30% 70%, rgba(243,207,203,0.08) 0%, transparent 40%),
            radial-gradient(ellipse at 70% 60%, rgba(212,176,106,0.05) 0%, transparent 45%)
          `,
        }}
      />

      {/* Subtle vertical reflection lines */}
      <svg
        width="100%"
        height="100%"
        style={{
          position: "absolute",
          inset: 0,
          opacity: 0.03,
        }}
      >
        <defs>
          <pattern id="mirrorLines" x="0" y="0" width="40" height="100%" patternUnits="userSpaceOnUse">
            <line x1="20" y1="0" x2="20" y2="100%" stroke="rgba(212,176,106,0.5)" strokeWidth="1" />
          </pattern>
        </defs>
        <rect width="100%" height="100%" fill="url(#mirrorLines)" />
      </svg>

      {/* Subtle curved reflections */}
      <div
        style={{
          position: "absolute",
          top: "15%",
          left: "10%",
          width: "80%",
          height: "200px",
          background: "linear-gradient(90deg, transparent 0%, rgba(255,255,255,0.15) 50%, transparent 100%)",
          transform: "rotate(-5deg)",
          borderRadius: "50%",
          filter: "blur(40px)",
          opacity: 0.5,
        }}
      />

      <div
        style={{
          position: "absolute",
          top: "50%",
          right: "5%",
          width: "60%",
          height: "150px",
          background: "linear-gradient(90deg, transparent 0%, rgba(212,176,106,0.08) 50%, transparent 100%)",
          transform: "rotate(8deg)",
          borderRadius: "50%",
          filter: "blur(35px)",
          opacity: 0.6,
        }}
      />
    </div>
  );
}
