import { useLayoutEffect, useRef, type HTMLAttributes } from "react";

type CanvasFloatingPanelProps = HTMLAttributes<HTMLDivElement> & {
    x: number;
    anchorTop: number;
    anchorBottom: number;
    placement?: "above" | "below" | "menu";
};

// Keep node controls outside the zoom transform and inside the usable canvas.
export function CanvasFloatingPanel({ x, anchorTop, anchorBottom, placement = "above", style, ...props }: CanvasFloatingPanelProps) {
    const ref = useRef<HTMLDivElement>(null);
    useLayoutEffect(() => {
        const panel = ref.current;
        const surface = panel?.parentElement;
        if (!panel || !surface) return;
        const chrome = Array.from(surface.querySelectorAll<HTMLElement>("[data-canvas-top-bar], [data-canvas-bottom-toolbar], [data-canvas-zoom-controls]"));
        const editor = placement === "above" ? surface.querySelector<HTMLElement>("[data-node-panel]") : null;
        const position = () => {
            const bounds = surface.getBoundingClientRect();
            let top = 8;
            let bottom = bounds.height - 8;
            for (const item of chrome) {
                if (placement === "menu") break;
                const box = item.getBoundingClientRect();
                if (item.hasAttribute("data-canvas-top-bar")) top = Math.max(top, box.bottom - bounds.top + 8);
                else bottom = Math.min(bottom, box.top - bounds.top - 8);
            }
            if (placement === "below") top += 60;
            const expanded = placement === "below" && bottom - top < 160;
            panel.dataset.expanded = String(expanded);
            if (expanded) { top = 8; bottom = bounds.height - 8; }
            if (editor?.dataset.expanded === "true") {
                panel.style.visibility = "hidden";
                return;
            }
            panel.style.maxWidth = `${Math.max(0, bounds.width - 16)}px`;
            panel.style.maxHeight = `${Math.max(0, bottom - top)}px`;
            const width = panel.offsetWidth;
            const height = panel.offsetHeight;
            const below = anchorBottom + 16;
            // Leave room for the node's action toolbar when flipping its editor above it.
            const above = anchorTop - height - (placement === "below" ? 76 : 14);
            let preferred = placement !== "above" ? (below + height <= bottom ? below : above) : above;
            const left = Math.max(8, Math.min(x - width / 2, bounds.width - width - 8));
            if (editor) {
                const box = editor.getBoundingClientRect();
                const y = Math.max(top, Math.min(preferred, bottom - height));
                if (left < box.right - bounds.left && left + width > box.left - bounds.left && y < box.bottom - bounds.top && y + height > box.top - bounds.top) preferred = box.top - bounds.top - height - 8;
            }
            panel.style.left = `${left}px`;
            panel.style.top = `${Math.max(top, Math.min(preferred, bottom - height))}px`;
            panel.style.visibility = "visible";
        };
        const observer = new ResizeObserver(position);
        [surface, panel, ...chrome].forEach((element) => observer.observe(element));
        if (editor) observer.observe(editor);
        const editorObserver = new MutationObserver(position);
        if (editor) editorObserver.observe(editor, { attributes: true, attributeFilter: ["style", "data-expanded"] });
        position();
        return () => { observer.disconnect(); editorObserver.disconnect(); };
    });

    return <div {...props} ref={ref} data-canvas-no-zoom style={{ ...style, position: "absolute" }} />;
}
