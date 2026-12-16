document.addEventListener("click", function (event) {
  const btn = event.target.closest("[data-password-toggle]");
  if (!btn) return;

  const box = btn.closest(".power-input-box");
  const input = box && box.querySelector("input");
  if (!input || input.disabled) return;

  const show = input.type === "password";
  input.type = show ? "text" : "password";
  btn.dataset.visible = show ? "true" : "false";
  btn.setAttribute("aria-label", show ? "Hide password" : "Show password");
  btn.setAttribute("aria-pressed", show ? "true" : "false");
});

window.showAuthStatus = function (statusEl, message, type) {
  statusEl.textContent = message;
  statusEl.className = type ? "status-message " + type : "status-message";
};
