type Host = Window & { aivozaCanvasRequest?: (request: Request, userID: number) => Promise<Response> };

export function connectAivoza() {
    const match = /^aivoza-canvas-([1-9]\d*)$/.exec(window.name);
    if (!match || parent === window || !((parent as Host).aivozaCanvasRequest)) throw new Error("请从本站工作台打开无限画布");
    const userID = Number(match[1]);
    const nativeFetch = window.fetch.bind(window);
    window.fetch = (input, init) => {
        const request = new Request(input, init);
        const url = new URL(request.url);
        if (url.origin === location.origin && url.pathname.startsWith('/api/v1/infinite-canvas/')) {
            const send = (parent as Host).aivozaCanvasRequest;
            if (!send) return Promise.reject(new Error('登录状态已改变，请重新打开画布'));
            return send(request, userID);
        }
        return nativeFetch(request);
    };
}
