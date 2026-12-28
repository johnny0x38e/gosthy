import assert from "node:assert/strict";
import { EventEmitter } from "node:events";
import { readFile } from "node:fs/promises";
import test from "node:test";

const template = await readFile(new URL("./pi-hook.js", import.meta.url), "utf8");
const load = (source) => import(`data:text/javascript;base64,${Buffer.from(source).toString("base64")}`);

function register(extension) {
  const handlers = {};
  extension({ on: (name, handler) => { handlers[name] = handler; } });
  return handlers;
}

test("agent_end sends only the event, not the turn messages", async () => {
  const previous = process.env.GOSTHY_SESSION;
  process.env.GOSTHY_SESSION = "test";
  const writes = [];
  globalThis.__gosthyTestSpawn = (_command, args) => {
    const child = new EventEmitter();
    child.stdin = new EventEmitter();
    child.stdin.end = (data) => writes.push({ args, data });
    child.unref = () => {};
    return child;
  };
  try {
    const source = template.replace('import { spawn } from "node:child_process";', "const spawn = globalThis.__gosthyTestSpawn;");
    const handlers = register((await load(source)).default);
    handlers.agent_end({ messages: [{ content: "x".repeat(100_000) }] });
    assert.deepEqual(writes, [{ args: ["pi", "agent_end"], data: "{}" }]);
  } finally {
    delete globalThis.__gosthyTestSpawn;
    if (previous === undefined) delete process.env.GOSTHY_SESSION;
    else process.env.GOSTHY_SESSION = previous;
  }
});

test("an early-exiting helper does not crash on a large write", { skip: process.platform === "win32" }, async () => {
  const previous = process.env.GOSTHY_SESSION;
  process.env.GOSTHY_SESSION = "test";
  try {
    const source = template.replace('"__GOSTHY_HOOK_PATH__"', '"/usr/bin/true"');
    const handlers = register((await load(source)).default);
    handlers.input({ text: "x".repeat(4_000_000) });
    // The pipe error is asynchronous; allow it to be delivered before ending.
    await new Promise((resolve) => setTimeout(resolve, 500));
  } finally {
    if (previous === undefined) delete process.env.GOSTHY_SESSION;
    else process.env.GOSTHY_SESSION = previous;
  }
});
