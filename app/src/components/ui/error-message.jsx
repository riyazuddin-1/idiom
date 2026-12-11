export default function ErrorMessage({ message }) {
  if (!message) return null;

  return (
    <p
      role="alert"
      className="rounded-bravo border border-red-500/40 bg-red-500/10 p-2 text-sm text-red-500"
    >
      {message}
    </p>
  );
}
