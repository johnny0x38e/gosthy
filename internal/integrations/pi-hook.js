// gosthy-hook: reports Pi Agent session state to Gosthy.
import { spawn } from "node:child_process";

const HOOK = "__GOSTHY_HOOK_PATH__";

function report(event, payload) {
  if (!process.env.GOSTHY_SESSION) return;
  try {
    const child = spawn(HOOK, ["pi", event], {
      stdio: ["pipe", "ignore", "ignore"],
      detached: true,
    });
    child.on("error", () => {});
    if (child.stdin) {
      child.stdin.end(JSON.stringify(payload || {}));
    }
    child.unref();
  } catch {}
}

export default function gosthyHook(pi) {
  // The prompt names the session; agent_start carries no text of its own.
  pi.on("input", (event) => {
    if (event?.source === "extension") return;
    const prompt = event?.text;
    if (typeof prompt === "string" && prompt.trim()) report("input", { prompt });
  });
  pi.on("agent_start", (event) => report("agent_start", event));
  pi.on("tool_call", (event) =>
    report("tool_call", { tool_name: event?.toolName || event?.name || "" }),
  );
  pi.on("agent_end", (event) => report("agent_end", event));
  pi.on("session_shutdown", () => report("session_shutdown", {}));
}
