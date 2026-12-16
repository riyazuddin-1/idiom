import { useState } from "react";

function getInitials(name = "") {
  const parts = String(name).trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

export default function Avatar({ src = "", name = "", size = 36, className = "" }) {
  const [failed, setFailed] = useState(false);

  return (
    <div
      className={`shrink-0 rounded-alpha border border-highlight bg-element text-contrast flex items-center justify-center overflow-hidden font-semibold select-none ${className}`}
      style={{ width: size, height: size, fontSize: Math.max(11, Math.round(size * 0.36)) }}
      aria-label={name || "User avatar"}
    >
      {src && !failed ? (
        <img
          src={src}
          alt={name || "Avatar"}
          className="w-full h-full object-cover"
          onError={() => setFailed(true)}
        />
      ) : (
        <span>{getInitials(name)}</span>
      )}
    </div>
  );
}
