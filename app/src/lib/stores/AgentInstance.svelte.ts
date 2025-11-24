import { bounceIn, cubicIn, cubicInOut, cubicOut, linear, sineIn } from "svelte/easing";
import { Tween } from "svelte/motion"
import type { Agent } from "$types";

export class AgentInstance {
    y: Tween<number> = new Tween(0, { easing: linear, duration: 400 })
    x: Tween<number> = new Tween(0, { easing: linear, duration: 400 })

    pos = $derived({ x: this.x.current, y: this.y.current });
    agent: Agent;

    constructor(x: number, y: number, agent: Agent) {
        this.x.set(x);
        this.y.set(y);
        this.agent = agent;
    }

    updatePos(x: number, y: number) {
        this.x.set(x);
        this.y.set(y);
    }
}
