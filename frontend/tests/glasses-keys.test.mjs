import assert from "node:assert/strict";
import test from "node:test";
import { EnterGesture } from "../src/glasses-keys.ts";

function setup(t) {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const actions = [];
    return [new EnterGesture(action => actions.push(action)), actions];
}

test("a quick double tap emits no single tap", t => {
    const [keys, actions] = setup(t);
    keys.down(false);
    keys.up();
    t.mock.timers.tick(100);
    keys.down(false);
    keys.up();
    t.mock.timers.tick(500);
    assert.deepEqual(actions, ["double_click"]);
});

test("a brief Enter press becomes a single tap", t => {
    const [keys, actions] = setup(t);
    keys.down(false);
    keys.up();
    assert.deepEqual(actions, []);
    t.mock.timers.tick(260);
    assert.deepEqual(actions, ["click"]);
});

test("tap then hold sends just long press and release", t => {
    const [keys, actions] = setup(t);
    keys.down(false);
    keys.up();
    t.mock.timers.tick(100);
    keys.down(false);
    t.mock.timers.tick(450);
    keys.down(false);
    keys.up();
    assert.deepEqual(actions, ["long_press", "long_press_release"]);
});

test("Shift+Enter is immediate and focus loss releases a held input", t => {
    const [keys, actions] = setup(t);
    keys.down(true);
    keys.up();
    keys.down(false);
    t.mock.timers.tick(450);
    keys.cancel();
    keys.up();
    assert.deepEqual(actions, ["double_click", "long_press", "long_press_release"]);
});
