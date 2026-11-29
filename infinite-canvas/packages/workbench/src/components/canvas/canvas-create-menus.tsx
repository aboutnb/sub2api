import { useEffect, useRef, useState } from "react";
import { ChevronRight, Puzzle } from "lucide-react";
import { getNodePluginId, listNodeDefinitions } from "@workbench/lib/canvas/node-registry";

import { canvasThemes } from "@workbench/lib/canvas-theme";
import { useThemeStore } from "@workbench/stores/use-theme-store";
import { CanvasMenuContent } from "./canvas-menu-content";
import type { Position } from "@infinite-canvas/shared/canvas/schema/canvas";
import { type ConnectionHandle } from "@workbench/types/canvas";

export type PendingConnectionCreate = {
    connection: ConnectionHandle;
    position: Position;
};

export function ConnectionCreateMenu({ pending, onClose }: { pending: PendingConnectionCreate; onClose: () => void }) {
    const theme = canvasThemes[useThemeStore((state) => state.theme)];

    return (
        <div
            className="rounded-xl border p-1.5 shadow-lg backdrop-blur"
            data-connection-create-menu
            style={{ background: theme.node.panel, borderColor: theme.node.stroke, color: theme.node.text }}
            onMouseDown={(event) => event.stopPropagation()}
            onPointerDown={(event) => event.stopPropagation()}
        >
            <CanvasMenuContent
                title="引用该节点生成"
                target={{ location: "canvas.connectionCreate", position: pending.position, ...pending.connection }}
                items={[]}
                onClose={onClose}
            />
        </div>
    );
}

export function NodeCreateMenu({ position, onClose }: { position: Position; onClose: () => void }) {
    const theme = canvasThemes[useThemeStore((state) => state.theme)];

    const menuRef = useRef<HTMLDivElement>(null);
    const [extensions, setExtensions] = useState(false);
    const hasExtensions = listNodeDefinitions().some((definition) => getNodePluginId(definition.type) !== "builtin" && definition.showInCreateMenu !== false);
    // Close automatically when clicking outside the menu.
    useEffect(() => {
        const handlePointerDown = (event: PointerEvent) => {
            if (menuRef.current && !menuRef.current.contains(event.target as Node)) onClose();
        };
        document.addEventListener("pointerdown", handlePointerDown, true);
        return () => document.removeEventListener("pointerdown", handlePointerDown, true);
    }, [onClose]);
    const panelClass = "rounded-xl border p-1.5 shadow-lg backdrop-blur";
    const panelStyle = { background: theme.node.panel, borderColor: theme.node.stroke, color: theme.node.text };
    return (
        <div
            ref={menuRef}
            data-canvas-no-zoom
            onPointerDown={(event) => event.stopPropagation()}
        >
            <div className={`${panelClass} relative`} style={panelStyle}>
                <CanvasMenuContent title="选择节点" target={{ location: "canvas.create", position, extensions: false }} items={[]} onClose={onClose} />
                {hasExtensions ? <button type="button" aria-expanded={extensions} className={`mt-0.5 flex min-h-14 w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left transition-colors hover:bg-black/5 dark:hover:bg-white/10 ${extensions ? "bg-black/5 dark:bg-white/10" : ""}`} onClick={() => setExtensions(!extensions)}>
                    <span className="grid size-5 shrink-0 place-items-center [&>svg]:size-4" style={{ color: theme.node.muted }}><Puzzle /></span>
                    <span className="min-w-0 flex-1">
                        <span className="block text-sm font-medium leading-5">扩展节点</span>
                        <span className="mt-0.5 block text-xs leading-4" style={{ color: theme.node.muted }}>插件提供的更多节点</span>
                    </span>
                    <ChevronRight className="size-4 opacity-45" />
                </button> : null}
            </div>
            {extensions ? <div className={`${panelClass} mt-1`} style={panelStyle}>
                <CanvasMenuContent title="扩展节点" target={{ location: "canvas.create", position, extensions: true }} items={[]} onClose={onClose} />
            </div> : null}
        </div>
    );
}
