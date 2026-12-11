import Button, { PrimaryButton } from "./button";

export default function Modal({
  children,
  onClose,
  title,
  style = "popup",
}) {
  const hasHeader = title !== undefined;

  return (
    <div
      className={`animate-fade-in fixed inset-0 z-50 flex bg-black/50 ${
        style === "right" ? "items-end justify-end" : "items-center justify-center"
      }`}
      onClick={onClose}
    >
      <div
        role="dialog"
        aria-modal="true"
        className={`bg-foreground flex flex-col gap-4 overflow-hidden border-2 border-highlight p-4 ${
          style === "right" ? "h-full w-fit" : "w-80"
        }`}
        onClick={(event) => event.stopPropagation()}
      >
        {hasHeader && (
          <div className="flex items-center justify-between">
            {title !== undefined && (
              <h2 className="text-lg font-bold">{title}</h2>
            )}
            <button
              type="button"
              aria-label="Close"
              className="cursor-pointer text-text/50 hover:text-text"
              onClick={onClose}
            >
              ✕
            </button>
          </div>
        )}
        {children}
      </div>
    </div>
  );
}

export function Dialog({
  onClose,
  title,
  description,
  actionLabel = "Delete",
  onAction,
  loading = false,
  actionClassName = "bg-element hover:bg-highlight text-text border border-highlight",
}) {
  return (
    <Modal onClose={onClose} title={title}>
      <div className="flex flex-col gap-4">
        <div className="text-base text-gray-300">{description}</div>
        <div className="flex gap-2 justify-end">
          <Button
            type="button"
            onClick={onClose}
            className="px-4 py-2 text-sm border border-highlight"
          >
            Cancel
          </Button>
          <PrimaryButton
            type="button"
            onClick={onAction}
            disabled={loading}
            className={`${actionClassName} rounded-none border border-highlight`}
          >
            {loading ? "Processing..." : actionLabel}
          </PrimaryButton>
        </div>
      </div>
    </Modal>
  );
}
