import { linear } from "svelte/easing";
import { Tween } from "svelte/motion"
import { Color } from "three";
import type { Agent } from "$types";

export class AgentInstance {
    y: Tween<number> = new Tween(0, { easing: linear, duration: 400 })
    x: Tween<number> = new Tween(0, { easing: linear, duration: 400 })

    z: Tween<number> = new Tween(0, { easing: linear, duration: 150 })

    scale: Tween<number> = new Tween(1.0, { easing: linear, duration: 100 })

    color: Color = $derived(new Color('white'));

    pos = $derived({ x: this.x.current, y: this.y.current, z: this.z.current });
    agent: Agent;

    constructor(x: number, y: number, agent: Agent) {
        this.x.set(x);
        this.y.set(y);
        this.agent = agent;

        this.scale.set(1.0);
        this.z.set(0.5);
    }

    updatePos(x: number, y: number) {
        this.x.set(x);
        this.y.set(y);
    }
}
