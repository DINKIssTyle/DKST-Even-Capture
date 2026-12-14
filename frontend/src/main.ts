import { EnterGesture } from "./glasses-keys";
import { Service } from "../bindings/github.com/dinkisstyle/dkst-even-capture/internal/desktop";

const get = <T extends HTMLElement>(id: string) => document.getElementById(id) as T;
const url = get<HTMLInputElement>("url");
const form = get<HTMLFormElement>("connect-form");
const connect = get<HTMLButtonElement>("connect");
const disconnect = get<HTMLButtonElement>("disconnect");
const dividerPackage = get<HTMLSpanElement>("divider-package");
const packageGroup = get<HTMLDivElement>("package-group");
const versionBadge = get<HTMLButtonElement>("version-badge");
const versionInput = get<HTMLInputElement>("version-input");
const packageButton = get<HTMLButtonElement>("package");
const folder = get<HTMLButtonElement>("folder");
const dividerRun = get<HTMLSpanElement>("divider-run");
const runGroup = get<HTMLDivElement>("run-group");
const runProject = get<HTMLButtonElement>("run-project");
const project = get<HTMLDetailsElement>("project");
const projectName = get<HTMLSpanElement>("project-name");
const projectLog = get<HTMLPreElement>("project-log");
const status = get<HTMLSpanElement>("connection-status");
const statusLabel = get<HTMLSpanElement>("connection-label");
const notice = get<HTMLParagraphElement>("notice");
const themeButton = get<HTMLButtonElement>("theme");
const preset = get<HTMLSelectElement>("preset");
const phoneFrame = get<HTMLDivElement>("phone-frame");
const phoneResolution = get<HTMLSpanElement>("phone-resolution");
const phoneRatio = get<HTMLSpanElement>("phone-ratio");
const capture = get<HTMLButtonElement>("capture");
const record = get<HTMLButtonElement>("record");
const recordIcon = get<HTMLSpanElement>("record-icon");
const recordLabel = get<HTMLSpanElement>("record-label");
const timer = get<HTMLSpanElement>("timer");
const save = get<HTMLButtonElement>("save");
const discard = get<HTMLButtonElement>("discard");
const hold = get<HTMLButtonElement>("hold");
const controls = document.querySelectorAll<HTMLButtonElement>(".control");
const glassesDisplay = get<HTMLDivElement>("glasses-display");
const glassesPanel = glassesDisplay.closest<HTMLElement>(".glasses-panel")!;

const phoneBrowser = get<HTMLDivElement>("phone-browser");
const phoneEmpty = get<HTMLDivElement>("phone-empty");
const glassesImage = get<HTMLImageElement>("glasses-image");
const glassesEmpty = get<HTMLDivElement>("glasses-empty");

let connected = false;
let simulatorStarted = false;
let session = 0;
let busy = false;
let busyLabel = "";
let selectedFolder = "";
let projectVersion = "";
let customVersion = "";
let editingVersion = false;
let versionError = false;
let canPackage = false;
let recording = false;
let pending = false;
let startedAt = 0;
let held = false;
let inputQueue = Promise.resolve();
let relayout = 0;
let displayedLayout = "";

function updateUI() {
    status.dataset.state = busyLabel ? "busy" : connected ? "connected" : "idle";
    statusLabel.textContent = busyLabel || (connected ? "Connected" : "Not connected");
    connect.disabled = busy || recording;
    disconnect.hidden = !simulatorStarted && !selectedFolder;
    disconnect.disabled = busy || recording;
    const showPackage = Boolean(selectedFolder) && canPackage;
    dividerPackage.hidden = !showPackage;
    packageGroup.hidden = !showPackage;
    versionBadge.hidden = editingVersion;
    versionInput.hidden = !editingVersion;
    const shownVersion = customVersion || projectVersion;
    versionBadge.textContent = shownVersion ? "v" + shownVersion : "v—";
    versionBadge.dataset.custom = String(Boolean(customVersion));
    versionBadge.title = customVersion
        ? `Custom version v${customVersion} (click to edit; clear to auto-increment)`
        : "Current version (Package increments +0.01; click to enter custom version)";
    versionBadge.disabled = busy || recording;
    versionInput.disabled = busy || recording;
    packageButton.disabled = busy || recording || !showPackage;
    folder.disabled = busy || recording;
    dividerRun.hidden = !selectedFolder;
    runGroup.hidden = !selectedFolder;
    runProject.disabled = busy || recording;
    url.disabled = busy || recording;
    glassesDisplay.tabIndex = connected && !busy ? 0 : -1;
    controls.forEach(button => { button.disabled = !connected || busy; });
    capture.disabled = busy || recording || !connected;
    record.hidden = pending;
    record.disabled = busy || (!connected && !recording);
    record.dataset.recording = String(recording);
    recordLabel.textContent = recording ? "Stop" : "Record";
    recordIcon.textContent = recording ? "stop_circle" : "radio_button_checked";
    save.hidden = !pending;
    discard.hidden = !pending;
    save.disabled = busy;
    discard.disabled = busy;
}

function message(text = "", error = false) {
    notice.textContent = text;
    notice.hidden = !text;
    notice.dataset.error = String(error);
}

function report(error: unknown) {
    const text = error instanceof Error ? error.message : String(error);
    message(text, true);
}

async function act(action: () => Promise<void>) {
    if (busy) return;
    enterGesture.cancel();
    release();
    busy = true;
    message();
    updateUI();
    try {
        await inputQueue;
        await action();
    } catch (error) {
        report(error);
    } finally {
        busy = false;
        busyLabel = "";
        updateUI();
    }
}

function resetPreview() {
    enterGesture.cancel();
    release();
    session++;
    connected = false;
    displayedLayout = "";
    phoneBrowser.hidden = true;
    phoneEmpty.hidden = false;
    glassesImage.hidden = true;
    glassesImage.removeAttribute("src");
    glassesEmpty.hidden = false;
}

async function connectTo(address: string) {
    let target: URL;
    const invalidURL = "Enter a valid plugin URL starting with http:// or https://.";
    try {
        target = new URL(address.trim());
    } catch {
        throw new Error(invalidURL);
    }
    if (target.protocol !== "https:" && target.protocol !== "http:") {
        throw new Error(invalidURL);
    }
    resetPreview();
    busyLabel = "Connecting to simulator…";
    updateUI();
    simulatorStarted = false;
    const hidden = await Service.Connect(target.href);
    simulatorStarted = true;
    connected = true;
    url.value = address.trim();
    phoneBrowser.hidden = false;
    phoneEmpty.hidden = true;
    glassesDisplay.focus({ preventScroll: true });
    layoutPhone();
    if (!hidden) message("The simulator windows are still visible. You can hide them in macOS.");
    void preview(session);
}

function layoutPhone() {
    if (!connected || relayout) return;
    relayout = requestAnimationFrame(() => {
        relayout = 0;
        if (!connected) return;
        const r = phoneBrowser.getBoundingClientRect();
        const [cssWidth, cssHeight] = preset.value === "iphone" ? [402, 874] : [360, 780];
        const bounds = [r.left, r.top, r.width, r.height, cssWidth, cssHeight].map(n => Math.round(n * 100) / 100);
        const key = bounds.join(",");
        if (key === displayedLayout) return;
        displayedLayout = key;
        void Service.LayoutPhone(bounds[0], bounds[1], bounds[2], bounds[3], cssWidth, cssHeight).catch(report);
    });
}

async function preview(next: number) {
    let failures = 0;
    while (next === session && connected) {
        try {
            const frame = await Service.Frame();
            if (next !== session) return;
            glassesImage.src = "data:image/png;base64," + frame;
            glassesImage.hidden = false;
            glassesEmpty.hidden = true;
            failures = 0;
        } catch (error) {
            if (next !== session) return;
            failures++;
            if (failures >= 10) {
                if (!recording && !busy) {
                    await Service.LayoutPhone(0, 0, 0, 0, 0, 0).catch(report);
                    if (next !== session) return;
                    resetPreview();
                    updateUI();
                    report(error);
                    return;
                }
                if (failures === 10) report(error);
            }
        }
        await new Promise<void>(resolve => window.setTimeout(resolve, recording ? 160 : 88));
    }
}

form.addEventListener("submit", event => {
    event.preventDefault();
    void act(() => connectTo(url.value));
});

folder.addEventListener("click", () => void act(async () => {
    const path = await Service.ChooseFolder();
    if (!path) return;
    selectedFolder = path;
    customVersion = "";
    editingVersion = false;
    const info = await Service.InspectProject(path);
    projectVersion = info.version;
    canPackage = info.hasAppJson;
    projectName.textContent = path.split("/").pop() || path;
    projectName.title = path;
    project.hidden = false;
    updateUI();
    runProject.focus();
}));

function commitVersionEdit(): boolean {
    if (!editingVersion) return true;
    editingVersion = false;
    const raw = versionInput.value.trim().replace(/^[vV]/, "").trim();
    if (!raw) {
        customVersion = "";
        versionError = false;
        updateUI();
        return true;
    }
    if (!/^[0-9]+(?:\.[0-9]+)+$/.test(raw)) {
        versionError = true;
        message("Enter a valid numeric version (e.g. 0.1.8).", true);
        updateUI();
        return false;
    }
    customVersion = raw;
    versionError = false;
    message();
    updateUI();
    return true;
}

function cancelVersionEdit() {
    if (!editingVersion) return;
    editingVersion = false;
    versionError = false;
    updateUI();
}

versionBadge.addEventListener("click", () => {
    if (busy || recording || !canPackage) return;
    editingVersion = true;
    versionError = false;
    versionInput.value = customVersion || projectVersion;
    updateUI();
    versionInput.focus();
    versionInput.select();
});

versionInput.addEventListener("keydown", event => {
    if (event.key === "Enter") {
        event.preventDefault();
        commitVersionEdit();
    } else if (event.key === "Escape") {
        event.preventDefault();
        cancelVersionEdit();
        versionBadge.focus();
    }
});

versionInput.addEventListener("blur", () => { commitVersionEdit(); });

packageButton.addEventListener("click", () => {
    if (!commitVersionEdit() || versionError) {
        versionError = false;
        return;
    }
    void act(async () => {
        busyLabel = "Packaging…";
        updateUI();
        try {
            const result = await Service.PackageProject(selectedFolder, customVersion);
            projectVersion = result.version;
            customVersion = "";
            message(`Packaged ${result.packageFile} (v${result.version})`);
        } catch (error) {
            project.open = true;
            throw error;
        }
    });
});

runProject.addEventListener("click", () => void act(async () => {
    busyLabel = "Starting dev server…";
    updateUI();
    let address: string;
    try {
        address = await Service.LaunchProject(selectedFolder);
    } catch (error) {
        project.open = true;
        throw error;
    }
    if (!address) {
        project.open = true;
        message("Could not detect the server URL. Check the development log and enter the URL manually.", true);
        url.focus();
        return;
    }
    url.value = address;
    await connectTo(address);
}));

disconnect.addEventListener("click", () => void act(async () => {
    await Service.Disconnect();
    simulatorStarted = false;
    resetPreview();
    project.hidden = true;
    project.open = false;
    projectLog.textContent = "";
    selectedFolder = "";
    projectVersion = "";
    customVersion = "";
    editingVersion = false;
    canPackage = false;
}));

preset.addEventListener("change", () => {
    const iphone = preset.value === "iphone";
    phoneFrame.style.setProperty("--phone-shape", iphone ? "1206 / 2622" : "1080 / 2340");
    phoneResolution.textContent = iphone ? "1206 × 2622" : "1080 × 2340";
    phoneRatio.textContent = iphone ? "9 : 19.57" : "9 : 19.5";
    layoutPhone();
});

function sendInput(action: string) {
    const inputSession = session;
    if (!connected) return;
    inputQueue = inputQueue.then(async () => {
        if (!connected || inputSession !== session) return;
        try {
            await Service.Input(action);
        } catch (error) {
            if (inputSession === session) report(error);
        }
    });
}

document.querySelectorAll<HTMLButtonElement>("[data-action]").forEach(button => {
    button.addEventListener("click", () => sendInput(button.dataset.action!));
});

function press() {
    if (held || hold.disabled) return;
    held = true;
    hold.setAttribute("aria-pressed", "true");
    sendInput("long_press");
}

function release() {
    if (!held) return;
    held = false;
    hold.setAttribute("aria-pressed", "false");
    sendInput("long_press_release");
}

const enterGesture = new EnterGesture(action => {
    if (action === "long_press") press();
    else if (action === "long_press_release") release();
    else sendInput(action);
});

glassesPanel.addEventListener("keydown", event => {
    if (!connected || busy || event.defaultPrevented || event.isComposing ||
        event.altKey || event.ctrlKey || event.metaKey) return;
    if (event.target !== glassesDisplay && !(event.target instanceof HTMLButtonElement && event.target.matches(".control"))) return;
    if (event.key === "ArrowUp" || event.key === "ArrowDown") {
        event.preventDefault();
        sendInput(event.key === "ArrowUp" ? "up" : "down");
    } else if (event.target === glassesDisplay && event.key === "Enter") {
        event.preventDefault();
        if (!event.repeat) enterGesture.down(event.shiftKey);
    }
});
glassesDisplay.addEventListener("keyup", event => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    enterGesture.up();
});
glassesDisplay.addEventListener("click", () => {
    if (connected && !busy) glassesDisplay.focus({ preventScroll: true });
});
glassesDisplay.addEventListener("blur", () => enterGesture.cancel());
window.addEventListener("blur", () => {
    enterGesture.cancel();
    release();
});

hold.addEventListener("pointerdown", event => {
    if (event.button !== 0) return;
    hold.setPointerCapture(event.pointerId);
    press();
});
hold.addEventListener("pointerup", release);
hold.addEventListener("pointercancel", release);
hold.addEventListener("lostpointercapture", release);
hold.addEventListener("keydown", event => {
    if (event.key === " " || event.key === "Enter") {
        event.preventDefault();
        if (!event.repeat) press();
    }
});
hold.addEventListener("keyup", event => {
    if (event.key === " " || event.key === "Enter") {
        event.preventDefault();
        release();
    }
});
hold.addEventListener("blur", release);

function updateTimer() {
    const elapsed = Math.floor((performance.now() - startedAt) / 1000);
    const minutes = Math.floor(elapsed / 60);
    timer.textContent = String(minutes).padStart(2, "0") + ":" + String(elapsed % 60).padStart(2, "0");
}

async function saveClip() {
    const path = await Service.SaveRecording();
    if (!path) return;
    pending = false;
    timer.textContent = "00:00";
    message("Saved to " + path);
}

async function stopClip() {
    updateTimer();
    recording = false;
    busyLabel = "Finalizing recording…";
    updateUI();
    try {
        await Service.StopRecording();
    } finally {
        busyLabel = "";
        updateUI();
    }
    pending = true;
    updateUI();
    await saveClip();
}

capture.addEventListener("click", () => void act(async () => {
    const path = await Service.SaveStill();
    if (path) message("Saved to " + path);
}));

record.addEventListener("click", () => void act(async () => {
    if (recording) {
        await stopClip();
        return;
    }
    await Service.StartRecording();
    startedAt = performance.now();
    recording = true;
    updateTimer();
}));

save.addEventListener("click", () => void act(saveClip));
discard.addEventListener("click", () => void act(async () => {
    await Service.DiscardRecording();
    pending = false;
    timer.textContent = "00:00";
}));

async function watch() {
    try {
        if (recording) {
            updateTimer();
            if (!busy && await Service.RecordingFinished()) {
                if (recording && !busy) void act(stopClip);
            }
        }
        if (!project.hidden) {
            const text = await Service.ProjectLog();
            if (text !== projectLog.textContent) {
                const atEnd = projectLog.scrollHeight - projectLog.scrollTop - projectLog.clientHeight < 8;
                projectLog.textContent = text;
                if (atEnd) projectLog.scrollTop = projectLog.scrollHeight;
            }
        }
    } catch (error) {
        report(error);
    } finally {
        window.setTimeout(() => void watch(), 450);
    }
}

function setTheme(light: boolean) {
    document.documentElement.dataset.theme = light ? "light" : "dark";
    themeButton.textContent = light ? "Dark" : "Light";
    themeButton.setAttribute("aria-label", light ? "Switch to dark theme" : "Switch to light theme");
    void Service.SetLightTheme(light).catch(report);
}

setTheme(localStorage.getItem("theme") === "light");
themeButton.addEventListener("click", () => {
    const light = document.documentElement.dataset.theme !== "light";
    localStorage.setItem("theme", light ? "light" : "dark");
    setTheme(light);
});

new ResizeObserver(layoutPhone).observe(document.querySelector(".workspace")!);
new ResizeObserver(layoutPhone).observe(phoneBrowser);
window.addEventListener("scroll", layoutPhone, {capture: true, passive: true});
window.addEventListener("resize", layoutPhone);
updateUI();
void watch();
