// Calls for the Alerts tab. Each rejects with an Error carrying the server's
// message, so it can be shown as is.

async function request(method, url, body) {
  const init = {method};
  if (body !== undefined) {
    // Also what keeps other web pages from making these requests (see
    // decodeJSON in internal/server).
    init.headers = {"Content-Type": "application/json"};
    init.body = JSON.stringify(body);
  }
  const r = await fetch(url, init);
  if (!r.ok) throw new Error((await r.text()).trim() || `${r.status} ${r.statusText}`);
  return r.status === 204 ? null : r.json();
}

export const getStatus = () => request("GET", "/api/alerts");
// patch: any subset of the settings fields (see alerts.SettingsPatch).
export const patchSettings = (patch) => request("PATCH", "/api/alerts/settings", patch);
// Resolves to [{channel, error?}] once every channel has answered.
export const sendTest = () => request("POST", "/api/alerts/test", {});
export const ignore = (process) => request("POST", "/api/alerts/ignore", {process});
export const unignore = (process) =>
  request("DELETE", `/api/alerts/ignore?process=${encodeURIComponent(process)}`);
