import { connectAivoza } from "./aivoza";
import { installRandomUUID } from "../../../../shared/browser-crypto";

installRandomUUID();

const startup = import("@infinite-canvas/workbench/startup/browser");
void Promise.all([startup, Promise.resolve().then(connectAivoza)]).then(async ([{ startBrowser }]) => {
    await startBrowser({ deferChannels: true });
    await import("./bootstrap");
}).catch((error) => {
    console.error("[web] startup failed", error);
    const root = document.getElementById("root")!;
    root.textContent = `暂时无法打开画布。${error instanceof Error ? error.message : "请确认登录状态和浏览器存储权限，然后重试。"}`;
    const button = document.createElement("button");
    button.textContent = "重试";
    button.onclick = () => location.reload();
    root.append(button);
});
