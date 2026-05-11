import { PawPrint } from "lucide-react";
import { useState, type FormEvent } from "react";
import type { CustomerSession } from "../types/auth";

type AuthMode = "login" | "signup";

interface AuthModalProps {
  mode: AuthMode;
  loading: boolean;
  onModeChange: (mode: AuthMode) => void;
  onClose: () => void;
  onLogin: (session: CustomerSession) => void;
  onSignup: (username: string, password: string) => void;
}

export function AuthModal({
  mode,
  loading,
  onModeChange,
  onClose,
  onLogin,
  onSignup,
}: AuthModalProps) {
  const [username, setUsername] = useState("customer1");
  const [password, setPassword] = useState("customer1pass");

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (mode === "signup") {
      onSignup(username.trim(), password);
      return;
    }

    onLogin({
      username: username.trim(),
      password,
    });
  }

  return (
    <div className="modal-backdrop">
      <form className="login-card auth-modal-card" onSubmit={handleSubmit}>
        <div className="confirm-header">
          <div>
            <div className="brand-row">
              <span className="brand-icon">
                <PawPrint size={24} />
              </span>
              <span>Pet Store</span>
            </div>

            <h1>{mode === "login" ? "Customer sign in" : "Create account"}</h1>
          </div>

          <button type="button" className="icon-button" onClick={onClose}>
            ×
          </button>
        </div>

        <p>
          {mode === "login"
            ? "Sign in to complete your purchase or checkout."
            : "Create a global customer account. You can use it to shop from any store."}
        </p>

        <div className="login-form">
          <label>
            Username
            <input
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              placeholder="customer1"
              required
            />
          </label>

          <label>
            Password
            <input
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="customer1pass"
              type="password"
              required
            />
          </label>

          <button className="primary-button full-width" disabled={loading}>
            {loading
              ? "Please wait..."
              : mode === "login"
                ? "Sign in"
                : "Create account"}
          </button>
        </div>

        <button
          type="button"
          className="ghost-button full-width"
          onClick={() => onModeChange(mode === "login" ? "signup" : "login")}
        >
          {mode === "login"
            ? "Need an account? Sign up"
            : "Already have an account? Sign in"}
        </button>

        <div className="login-hint">
          Demo customer: <strong>customer1/customer1pass</strong>. Merchant
          credentials should fail here.
        </div>
      </form>
    </div>
  );
}