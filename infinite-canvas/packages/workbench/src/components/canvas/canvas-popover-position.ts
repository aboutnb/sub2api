import type { CSSProperties } from "react";

export function canvasPopoverPosition(rect: DOMRect, preferredWidth: number, placement = "topLeft"): CSSProperties {
    const margin = 12;
    const gap = 8;
    const width = Math.min(preferredWidth, window.innerWidth - margin * 2);
    const above = Math.max(0, rect.top - gap - margin);
    const below = Math.max(0, window.innerHeight - rect.bottom - gap - margin);
    const preferTop = placement.startsWith("top");
    const useTop = preferTop ? above >= Math.min(260, below) : below < Math.min(260, above);
    const left = placement.endsWith("Right") ? rect.right - width : placement === "top" || placement === "bottom" ? rect.left + rect.width / 2 - width / 2 : rect.left;
    return {
        position: "fixed",
        zIndex: 1200,
        width,
        left: Math.max(margin, Math.min(window.innerWidth - width - margin, left)),
        ...(useTop ? { bottom: Math.max(margin, window.innerHeight - rect.top + gap), maxHeight: above } : { top: Math.max(margin, rect.bottom + gap), maxHeight: below }),
        overflowY: "auto",
    };
}
