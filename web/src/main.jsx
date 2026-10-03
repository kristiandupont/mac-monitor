import {renderer} from "@b9g/crank/dom";
import App from "./App.jsx";
import {Login} from "./Login.jsx";

const root = document.getElementById("app");

// Requests from the Mac itself are always allowed; other devices log in first.
fetch("/api/session")
  .then((r) => renderer.render(r.status === 401 ? <Login /> : <App />, root))
  .catch(() => renderer.render(<App />, root)); // App shows the connection error
