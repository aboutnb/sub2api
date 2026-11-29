import { workbenchViteConfig } from "../../packages/workbench/vite";

const config = workbenchViteConfig(new URL("./", import.meta.url));
export default { ...config, base: '/infinite-canvas-app/', build: { outDir: '../../../backend/internal/web/dist/infinite-canvas-app', emptyOutDir: true }, server: { ...config.server, port: 5175 } };
