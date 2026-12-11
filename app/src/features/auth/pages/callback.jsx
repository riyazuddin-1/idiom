import { useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { authenticate } from "@/platform/api/auth";
import Spinner from "@/components/ui/spinner";
import ErrorMessage from "@/components/ui/error-message";

export default function Callback() {
  const [searchParams] = useSearchParams();
  const code = searchParams.get("code");
  const [status, setStatus] = useState(code ? "pending" : "failure");

  useEffect(() => {
    if (!code) return;

    authenticate(code)
      .then(() => setStatus("success"))
      .catch(() => setStatus("failure"));
  }, [code]);

  useEffect(() => {
    if (status === "failure") {
      const timer = setTimeout(() => {
        window.location.href = "/";
      }, 1500);
      return () => clearTimeout(timer);
    }

    if (status === "success") {
      window.location.href = "/console";
    }
  }, [status]);

  return (
    <div className="min-h-screen bg-background text-text flex items-center justify-center p-6">
      <div className="max-w-sm w-full p-6 rounded-bravo border border-highlight bg-foreground text-center space-y-3">
        {status === "pending" && <Spinner label="Authenticating" />}
        {status === "failure" && (
          <ErrorMessage message="Failed to authenticate. Redirecting..." />
        )}
        {status === "success" && (
          <p className="text-sm text-contrast">Authenticated. Redirecting to console...</p>
        )}
      </div>
    </div>
  );
}
