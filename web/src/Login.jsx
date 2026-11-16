import { Footer } from "./components/Footer.jsx";

// Shown to other devices until they log in. On success the page reloads so
// App starts fresh with the session cookie.
export function* Login() {
  let error = null;
  let busy = false;

  const submit = (ev) => {
    ev.preventDefault();
    busy = true;
    error = null;
    this.refresh();
    fetch("/api/session", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({password: ev.target.elements.password.value}),
    })
      .then(async (r) => {
        if (r.ok) return window.location.reload();
        error = r.status === 401 ? "Wrong password." : (await r.text()) || `Error ${r.status}`;
        busy = false;
        this.refresh();
      })
      .catch((e) => {
        error = String(e);
        busy = false;
        this.refresh();
      });
  };

  while (true) {
    yield (
      <div style="max-width: 320px; margin: 120px auto; padding: 0 24px;">
        <h1 style="font-size: 28px; font-weight: 100; color: #e6edf3; letter-spacing: 0.02em; text-shadow: 0 0 2px #088, 0 0 6px #088, 0 0 10px #088; margin-bottom: 24px;">
          Mac Monitor
        </h1>
        <form onsubmit={submit} style="display: flex; flex-direction: column; gap: 10px;">
          <input
            name="password"
            type="password"
            autocomplete="current-password"
            placeholder="Password"
            autofocus
            style="background: #0d1117; border: 1px solid #30363d; border-radius: 6px; color: #e6edf3; padding: 8px 12px; font-size: 14px;"
          />
          <button
            type="submit"
            disabled={busy}
            style="padding: 8px 12px; border-radius: 6px; border: 1px solid #58a6ff; background: #1c2d3f; color: #58a6ff; font-size: 14px; cursor: pointer;"
          >
            {busy ? "Logging in…" : "Log In"}
          </button>
          {error && <p style="color: #f85149; font-size: 13px;">{error}</p>}
        </form>
        <p style="color: #6e7681; font-size: 12px; margin-top: 24px;">
          The password is set in the Mac Monitor menu bar item on the monitored Mac.
        </p>
        <Footer />
      </div>
    );
  }
}
