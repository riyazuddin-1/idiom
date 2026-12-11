import { AUTH_LOGIN_URL } from "@/platform/config/env";
import { PrimaryButton } from "@/components/ui/button";

const handleAuthAction = () => {
  window.location.href = AUTH_LOGIN_URL;
};

export default function HomePage() {
  return (
    <div className="min-h-screen bg-background text-text flex flex-col">
      <header className="border-b border-highlight px-6 py-4 flex items-center justify-between max-w-6xl w-full mx-auto">
        <div className="flex items-center gap-2.5 font-semibold text-lg text-contrast">
          <span className="size-8 rounded-bravo bg-contrast text-background flex items-center justify-center font-bold">
            I
          </span>
          Idiom
        </div>

        <nav className="hidden md:flex items-center gap-6 text-sm text-text/75">
          <a href="#features" className="hover:text-contrast transition-colors">
            Features
          </a>
          <a href="#architecture" className="hover:text-contrast transition-colors">
            How it works
          </a>
          <a href="#auth" className="hover:text-contrast transition-colors">
            Authentication
          </a>
        </nav>

        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={handleAuthAction}
            className="cursor-pointer px-4 py-2 text-sm rounded-alpha border border-highlight hover:bg-highlight transition-colors"
          >
            Log in
          </button>
          <PrimaryButton onClick={handleAuthAction} className="text-sm font-medium">
            Get started
          </PrimaryButton>
        </div>
      </header>

      <main className="flex-1 max-w-6xl w-full mx-auto px-6 py-16 space-y-20">
        <section className="text-center max-w-3xl mx-auto space-y-6">
          <div className="inline-flex items-center gap-2 px-3 py-1 rounded-alpha border border-highlight bg-foreground text-xs text-text/80">
            <span className="size-2 rounded-alpha bg-accent" />
            Identity infrastructure for product teams
          </div>

          <h1 className="text-4xl md:text-5xl font-bold tracking-tight text-contrast leading-tight">
            Authentication for the modern product stack. One platform.
          </h1>

          <p className="text-base md:text-lg text-text/75 leading-relaxed">
            Bring secure sign-in, identity, and application access under one roof.
            Launch workspaces, onboard projects, and ship a polished auth experience
            without maintaining the whole stack yourself.
          </p>

          <div className="pt-2 flex justify-center gap-4">
            <PrimaryButton onClick={handleAuthAction} className="px-6 py-2.5 font-medium">
              Start building free
            </PrimaryButton>
          </div>
        </section>

        <section
          id="features"
          className="grid grid-cols-1 md:grid-cols-3 gap-6"
        >
          <div className="p-6 rounded-bravo border border-highlight bg-foreground space-y-2">
            <h3 className="font-semibold text-contrast">Multi-tenant Organizations</h3>
            <p className="text-sm text-text/75">
              Group projects under isolated organizations with role-based membership controls.
            </p>
          </div>
          <div className="p-6 rounded-bravo border border-highlight bg-foreground space-y-2">
            <h3 className="font-semibold text-contrast">Dedicated Project Auth</h3>
            <p className="text-sm text-text/75">
              Configure redirect URLs, allowed origins, and login flows per project.
            </p>
          </div>
          <div className="p-6 rounded-bravo border border-highlight bg-foreground space-y-2">
            <h3 className="font-semibold text-contrast">JWKS & Short-lived Tokens</h3>
            <p className="text-sm text-text/75">
              Standard RSA JWT verification via public JWKS endpoints and refresh rotation.
            </p>
          </div>
        </section>
      </main>
    </div>
  );
}
