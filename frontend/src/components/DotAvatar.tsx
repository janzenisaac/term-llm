// Keep each conversation recognizable without storing a separate color preference.
const dotColors = ['#53b7a6', '#f4a578', '#d2a6ef', '#f3cd69', '#80b9f8', '#f592ae'];

export function DotAvatar({ sessionId }: { sessionId: string }) {
  let hash = 0;
  for (const char of sessionId) hash = (hash * 31 + char.charCodeAt(0)) >>> 0;
  const slot = hash % dotColors.length;
  return (
    <svg
      class="session-dot-icon"
      viewBox="0 0 64 64"
      aria-hidden="true"
      style={{ '--dot-gaze-delay': `-${slot * 1.7}s` }}
    >
      <circle cx="32" cy="32" r="32" fill={dotColors[slot]} />
      <g class="session-dot-eyes" stroke="#182529" stroke-linecap="round">
        <path d="m33 18 5 8" stroke-width="7" />
        <path d="m46 12 5 8" stroke-width="4.5" />
      </g>
    </svg>
  );
}
