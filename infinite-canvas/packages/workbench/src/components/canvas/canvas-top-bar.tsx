import type { ScopeBinding } from "@infinite-canvas/plugin-sdk/runtime";
import { UserStatusActions } from "@workbench/components/layout/user-status-actions";

export function CanvasTopBar({ canvasScope }: { canvasScope: ScopeBinding }) {
    return <div data-canvas-top-bar className="pointer-events-none absolute left-0 right-0 top-0 z-50 flex min-h-16 flex-wrap items-center justify-between gap-y-1 pl-1 pr-2 @min-[768px]/canvas:h-16 @min-[768px]/canvas:flex-nowrap @min-[768px]/canvas:pr-4">
        <div className="pointer-events-auto flex min-w-0 items-center gap-2">
            <UserStatusActions variant="canvas" region="canvas-leading" canvasScope={canvasScope} />
        </div>
        <div className="pointer-events-auto flex max-w-full items-center gap-1.5 overflow-x-auto [&>*]:shrink-0">
            <UserStatusActions variant="canvas" canvasScope={canvasScope} />
        </div>
    </div>;
}
