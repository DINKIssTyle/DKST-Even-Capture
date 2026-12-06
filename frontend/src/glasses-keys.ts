const doubleTapDelay = 260;
const longPressDelay = 450;

type EnterAction = "click" | "double_click" | "long_press" | "long_press_release";

export class EnterGesture {
    private key: "up" | "down" | "holding" | "shortcut" = "up";
    private secondTap = false;
    private tapTimer: ReturnType<typeof setTimeout> | undefined;
    private holdTimer: ReturnType<typeof setTimeout> | undefined;

    private readonly emit: (action: EnterAction) => void;

    constructor(emit: (action: EnterAction) => void) {
        this.emit = emit;
    }

    down(doubleShortcut: boolean) {
        if (this.key !== "up") return;
        this.secondTap = this.tapTimer !== undefined;
        clearTimeout(this.tapTimer);
        this.tapTimer = undefined;
        if (doubleShortcut) {
            this.key = "shortcut";
            this.emit("double_click");
            return;
        }
        this.key = "down";
        this.holdTimer = setTimeout(() => {
            this.key = "holding";
            this.emit("long_press");
        }, longPressDelay);
    }

    up() {
        clearTimeout(this.holdTimer);
        const key = this.key;
        this.key = "up";
        if (key === "holding") {
            this.emit("long_press_release");
        } else if (key === "down") {
            if (this.secondTap) {
                this.emit("double_click");
            } else {
                this.tapTimer = setTimeout(() => {
                    this.tapTimer = undefined;
                    this.emit("click");
                }, doubleTapDelay);
            }
        }
    }

    cancel() {
        clearTimeout(this.tapTimer);
        clearTimeout(this.holdTimer);
        this.tapTimer = undefined;
        if (this.key === "holding") this.emit("long_press_release");
        this.key = "up";
    }
}
