import { FormEvent, useState } from "react";
import { Lock, PawPrint } from "lucide-react";
import type { CustomerSession } from "../types/auth";

interface LoginScreenProps {
  errorMessage: string;
  isLoading: boolean;
  onLogin: (session: CustomerSession) => void;
}

export function LoginScreen({
  errorMessage,
  isLoading,
  onLogin,
}: LoginScreenProps) {
  const [username, setUsername] = useState("customer1");
  const [password, setPassword] = useState("customer1pass");
  const [storeId, setStoreId] = useState("store_1");

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    onLogin({
      username: username.trim(),
      password,
      storeId: storeId.trim(),
    });
  }

  return (
    <main className="login-page">
      <section className="login-card">
        <div className="brand-row">
          <span className="brand-icon">
            <PawPrint size={24} />
          </span>
          <span>Pet Store</span>
        </div>

        <h1>Customer login</h1>
        <p>
          Sign in with customer credentials to browse available pets from a
          merchant store.
        </p>

        {errorMessage && <div className="login-error">{errorMessage}</div>}

        <form className="login-form" onSubmit={handleSubmit}>
          <label>
            Username
            <input
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              placeholder="customer1"
              autoComplete="username"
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
              autoComplete="current-password"
              required
            />
          </label>

          <label>
            Store ID
            <input
              value={storeId}
              onChange={(event) => setStoreId(event.target.value)}
              placeholder="store_1"
              required
            />
          </label>

          <button className="primary-button full-width" disabled={isLoading}>
            <Lock size={17} />
            {isLoading ? "Signing in..." : "Enter store"}
          </button>
        </form>

        <div className="login-hint">
          Try <strong>customer1/customer1pass</strong>. Merchant credentials
          should be rejected for this customer storefront.
        </div>
      </section>
    </main>
  );
}