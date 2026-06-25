import { Flame } from "lucide-react";

interface StreakBurstProps {
  activeDays: number;
  isVisible: boolean;
}

const particles = Array.from({ length: 18 }, (_, index) => index);
const edgeFlames = [
  { top: "7%", left: "12%", size: 34, rotate: "-18deg", delay: "40ms" },
  { top: "8%", right: "14%", size: 28, rotate: "16deg", delay: "120ms" },
  { top: "23%", left: "5%", size: 26, rotate: "-10deg", delay: "180ms" },
  { top: "28%", right: "5%", size: 30, rotate: "14deg", delay: "80ms" },
  { bottom: "23%", left: "6%", size: 30, rotate: "12deg", delay: "160ms" },
  { bottom: "22%", right: "6%", size: 26, rotate: "-14deg", delay: "220ms" },
  { bottom: "8%", left: "16%", size: 28, rotate: "18deg", delay: "100ms" },
  { bottom: "7%", right: "13%", size: 36, rotate: "-18deg", delay: "20ms" },
];

export function StreakBurst({ activeDays, isVisible }: StreakBurstProps) {
  if (!isVisible) return null;

  return (
    <div className="pointer-events-none fixed inset-0 z-[80] flex items-center justify-center overflow-hidden">
      <div className="absolute inset-0 bg-sky-950/10 animate-streak-backdrop" />
      {particles.map((particle) => (
        <span
          key={particle}
          className="streak-particle"
          style={
            {
              "--particle-rotate": `${particle * 20}deg`,
              "--particle-distance": `${120 + (particle % 5) * 22}px`,
              "--particle-delay": `${(particle % 6) * 28}ms`,
            } as React.CSSProperties
          }
        />
      ))}
      {edgeFlames.map((flame, index) => (
        <Flame
          key={index}
          size={flame.size}
          className="streak-edge-flame fill-sky-300 text-sky-500"
          style={
            {
              top: flame.top,
              right: flame.right,
              bottom: flame.bottom,
              left: flame.left,
              "--edge-flame-rotate": flame.rotate,
              "--edge-flame-delay": flame.delay,
            } as React.CSSProperties
          }
        />
      ))}

      <div className="relative flex flex-col items-center justify-center animate-streak-pop">
        <div className="absolute h-44 w-44 rounded-full bg-sky-300/20 blur-2xl" />
        <Flame size={132} className="relative z-10 fill-sky-400 text-sky-500 drop-shadow-[0_18px_28px_rgba(14,165,233,0.32)]" />
        <div className="relative z-20 -mt-8 rounded-2xl border border-white/80 bg-white/90 px-5 py-1.5 text-4xl font-black text-sky-500 shadow-lg animate-streak-number">
          {activeDays}
        </div>
        <div className="relative z-20 mt-2 rounded-full border border-white/80 bg-white/90 px-4 py-1.5 text-xs font-extrabold uppercase tracking-[0.22em] text-sky-700 shadow-md backdrop-blur-md">
          дней подряд
        </div>
      </div>
    </div>
  );
}
