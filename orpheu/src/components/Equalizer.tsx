export default function Equalizer({ className = "" }: { className?: string }) {
  return (
    <span
      className={`inline-flex h-3 items-end gap-[2px] ${className}`}
      aria-hidden="true"
    >
      {[0, 1, 2, 3].map((i) => (
        <span
          key={i}
          className="w-[3px] origin-bottom rounded-full bg-emerald-400"
          style={{
            height: "100%",
            animation: `eq 0.9s ease-in-out ${i * 0.15}s infinite`,
          }}
        />
      ))}
    </span>
  );
}
