import { useState } from "react";
import EyeIcon from "./icons/eye";

export default function PowerInput({
  label = "",
  type = "text",
  id = "",
  placeholder = "",
  value = "",
  onChange = () => {},
  required = false,
  disabled = false,
  autoFocus = false,
}) {
  const [inputType, setInputType] = useState(type);

  return (
    <div className="w-full">
      {label && (
        <label className="block text-xs font-medium mb-1" htmlFor={id}>
          {label}
          {required ? " *" : ""}
        </label>
      )}
      <div
        className={`text-base bg-background text-text rounded-lg flex justify-center items-center border border-highlight transition-colors focus-within:border-contrast ${
          disabled ? "opacity-50 cursor-not-allowed" : ""
        }`}
      >
        <input
          placeholder={placeholder || label}
          className="w-full p-2 bg-transparent outline-none disabled:text-gray-500 disabled:cursor-not-allowed"
          type={inputType}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          id={id}
          required={required}
          disabled={disabled}
          autoFocus={autoFocus}
        />

        {type === "password" && !disabled && (
          <button
            type="button"
            className="m-2 cursor-pointer text-gray-400 hover:text-text transition-colors"
            onClick={() =>
              setInputType(inputType === "text" ? "password" : "text")
            }
            aria-label={inputType === "text" ? "Hide password" : "Show password"}
          >
            <EyeIcon size="16px" slash={inputType === "password"} />
          </button>
        )}
      </div>
    </div>
  );
}
