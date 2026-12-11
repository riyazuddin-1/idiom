export default function Spinner({ label = "Loading" }) {
  return (
    <span role="status" aria-label={label} className="inline-flex items-center gap-2">
      <span className="size-4 animate-spin rounded-alpha border-2 border-highlight border-t-transparent" />
      <span className="text-xs text-gray-500">{label}...</span>
    </span>
  );
}
