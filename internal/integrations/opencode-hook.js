// gosthy-hook: reports OpenCode (v2) session state to Gosthy.
import { spawn } from "node:child_process";

const HOOK = "__GOSTHY_HOOK_PATH__";

function report(event, payload) {
  if (!process.env.GOSTHY_SESSION) return;
  try {
    const child = spawn(HOOK, ["opencode", event], {
      stdio: ["pipe", "ignore", "ignore"],
      detached: true,
    });
    child.on("error", () => {});
    child.stdin.on("error", () => {});
    child.stdin.end(JSON.stringify(payload || {}));
    child.unref();
  } catch {}
}

function reportTool(input) {
  report("tool.execute.before", { tool_name: input?.tool || input?.name || "" });
}

function reportEvent(event) {
  const { type, data, properties } = event;
  const payload = properties ?? data ?? event;
  switch (type) {
    case "session.execution.started":
      report("session.status", { status: { type: "busy" } });
      break;
    case "session.execution.interrupted":
      report("session.idle", payload);
      break;
    case "session.renamed":
      report("session.updated", payload);
      break;
    case "session.execution.failed":
      report(type, { message: payload.error?.message ?? payload.message ?? payload.error });
      break;
    case "session.status":
      report(type, { ...payload, message: payload.status?.message ?? payload.message });
      break;
    case "session.idle":
    case "session.error":
    case "session.updated":
    case "session.execution.succeeded":
    case "permission.asked":
    case "permission.updated":
      report(type, payload);
      break;
  }
}

async function forwardEvents(events) {
  for await (const event of events) {
    reportEvent(event);
  }
}

export default {
  id: "gosthy-hook",
  setup: async (ctx) => {
    if (!process.env.GOSTHY_SESSION) return;
    await ctx.tool.hook("execute.before", reportTool);
    forwardEvents(ctx.event.subscribe()).catch(() => {});
  },
  server: async () => ({
    event: async ({ event }) => {
      if (event) reportEvent(event);
    },
    "tool.execute.before": async (input) => reportTool(input),
  }),
};
