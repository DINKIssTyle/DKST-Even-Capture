((origin) => {
    if (location.origin !== origin) return;
    const native = window.webkit.messageHandlers.dkstEvenPhone;
    const send = async (type, args) => JSON.parse(await native.postMessage({ type, args }));

    window.flutter_inappwebview = {
        callHandler: async (name, ...args) => {
            const result = await send("call", [name, ...args]);
            if (result.error) throw new Error(result.error);
            return result.value;
        },
    };
    async function dispatchEvents() {
        while (typeof window._listenEvenAppMessage !== "function") {
            await new Promise(resolve => setTimeout(resolve, 100));
        }
        while (true) {
            try {
                for (const event of await send("events", [])) {
                    try {
                        window._listenEvenAppMessage(...event);
                    } catch (error) {
                        console.error("EvenHub event handler", error);
                    }
                }
            } catch {
                return;
            }
        }
    }
    void dispatchEvents();
})(__DKST_PLUGIN_ORIGIN__);
