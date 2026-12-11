export default function Button({
  type = "button",
  className = "",
  ariaLabel,
  ...props
}) {
  return (
    <button
      type={type}
      title={ariaLabel}
      aria-label={ariaLabel}
      className={`cursor-pointer p-1 disabled:opacity-50 ${className}`}
      {...props}
    />
  );
}

export function PrimaryButton({
  type = "button",
  className = "",
  ariaLabel,
  ...props
}) {
  return (
    <button
      type={type}
      title={ariaLabel}
      aria-label={ariaLabel}
      className={`cursor-pointer bg-contrast text-foreground p-2 px-4 rounded-alpha disabled:opacity-50 ${className}`}
      {...props}
    />
  );
}
