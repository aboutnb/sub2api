import { useEffect, useLayoutEffect, useRef } from "react";
import { createPortal } from "react-dom";

import { CanvasMenuContent } from "./canvas-menu-content";
import { canvasThemes } from "@workbench/lib/canvas-theme";
import { useThemeStore } from "@workbench/stores/use-theme-store";
import type { ContextMenuState } from "@workbench/types/canvas";

export function CanvasNodeContextMenu({ menu, onClose }: { menu: ContextMenuState; onClose: () => void }) {
    const theme = canvasThemes[useThemeStore((state) => state.theme)];
    const ref = useRef<HTMLDivElement>(null);
    useLayoutEffect(() => {
        const element = ref.current;
        if (!element) return;
        const position = () => {
            element.style.left = `${Math.max(8, Math.min(menu.x, window.innerWidth - element.offsetWidth - 8))}px`;
            element.style.top = `${Math.max(8, Math.min(menu.y, window.innerHeight - element.offsetHeight - 8))}px`;
        };
        const observer = new ResizeObserver(position);
        observer.observe(element);
        window.addEventListener("resize", position);
        position();
        return () => { observer.disconnect(); window.removeEventListener("resize", position); };
    }, [menu.x, menu.y]);

    useEffect(() => {
        // 菜单及其 React Portal 的 pointerdown 在下方容器停止传播，其余点击关闭菜单。
        window.addEventListener("pointerdown", onClose);
        return () => window.removeEventListener("pointerdown", onClose);
    }, [onClose]);

    return createPortal(
        <div
            ref={ref}
            role="dialog"
            aria-label="节点操作菜单"
            className="thin-scrollbar fixed z-[1200] min-w-44 max-h-[calc(100dvh-16px)] max-w-[calc(100vw-16px)] overflow-auto rounded-xl border p-1 shadow-2xl"
            data-canvas-no-zoom
            style={{ left: menu.x, top: menu.y, background: theme.toolbar.panel, borderColor: theme.toolbar.border, color: theme.node.text }}
            onPointerDown={(event) => event.stopPropagation()}
        >
            <CanvasMenuContent
                target={menu.type === "node" ? { location: "canvas.nodeContext", position: { x: menu.x, y: menu.y }, nodeId: menu.nodeId } : { location: "canvas.connectionContext", position: { x: menu.x, y: menu.y }, connectionId: menu.connectionId }}
                items={[]}
                onClose={onClose}
            />
        </div>,
        document.body,
    );
}
