export default function ChevronIcon({
  size = "24px",
  up = false,
  down = false,
}) {
  const paths = {
    up: "m6 16 6-6 6 6",
    down: "m6 12 6 6 6-6",
    both: "M7 8 L12 4 L17 8 M7 16 L12 20 L17 16",
  };

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path
        d={up && down ? paths.both : up ? paths.up : paths.down}
        stroke="var(--icon-color)"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
