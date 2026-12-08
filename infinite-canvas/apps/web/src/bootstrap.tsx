import React, { useEffect } from "react";
import { createRoot } from "react-dom/client";
import "@infinite-canvas/workbench/styles/app.css";
import { RouterProvider } from "react-router-dom";

import { AppProviders } from "@infinite-canvas/workbench/components/layout/app-providers";

import { initAnalytics } from "@/lib/analytics";
import { router } from "./router";

import { NavigationContext } from "@infinite-canvas/workbench/constant/navigation-tools";
import { navigationTools } from "./navigation";
import { loadChannelConfig, useConfigStore } from "@workbench/stores/use-config-store";

function CanvasApp() {
    const status = useConfigStore(state => state.channelLoadStatus);
    const refresh = () => { void loadChannelConfig().catch(error => console.error("[canvas] model refresh failed", error)); };
    useEffect(() => { refresh(); }, []);
    return <>
        {status !== "ready" && <div role="status" className="bg-background text-muted-foreground px-4 py-2 text-sm">
            {status === "error" ? "模型刷新失败，仍可查看和编辑画布。" : "正在刷新最新分组与模型，可先查看和编辑画布，暂不可生成。"}
            {status === "error" && <button className="ml-3 underline" onClick={refresh}>重试</button>}
        </div>}
        <RouterProvider router={router} />
    </>;
}

initAnalytics();
document.body.style.fontFamily = '"SF Pro Display","SF Pro Text","PingFang SC","Microsoft YaHei","Helvetica Neue",sans-serif';

createRoot(document.getElementById("root")!).render(
    <React.StrictMode>
        <NavigationContext.Provider value={navigationTools}>
            <AppProviders>
                <CanvasApp />
            </AppProviders>
        </NavigationContext.Provider>
    </React.StrictMode>,
);
