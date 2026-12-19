const defaultOrigin = import.meta.env.DEV
  ? "http://localhost:8080"
  : "https://idiom-identity.onrender.com";

export const AUTH_BASE =
  import.meta.env.VITE_AUTH_API_URL || `${defaultOrigin}/api/v1`;

export const AUTH_LOGIN_URL =
  import.meta.env.VITE_AUTH_LOGIN_URL || `${defaultOrigin}/idiom/login`;
