import { linear } from "svelte/easing";
import { Tween } from "svelte/motion"
import { Color } from "three";
import type { Agent } from "$types";


export const agentColorMap: Record<Agent['profession'], string> = {
    worker: 'blue',
    teacher: 'green',
    doctor: 'red',
    resident: 'yellow',
}

export class AgentInstance {
    y: Tween<number> = new Tween(0, { easing: linear, duration: 400 })
    x: Tween<number> = new Tween(0, { easing: linear, duration: 400 })

    z: Tween<number> = new Tween(0, { easing: linear, duration: 150 })

    scale: Tween<number> = new Tween(1.0, { easing: linear, duration: 100 })

    defaultColor: Color;
    color: Color;

    pos = $derived({ x: this.x.current, y: this.y.current, z: this.z.current });
    agent: Agent;

    constructor(x: number, y: number, agent: Agent) {
        this.x.set(x);
        this.y.set(y);
        this.agent = agent;

        this.defaultColor = $state(new Color(agentColorMap[agent.profession.toLowerCase()] || 'white'));
        this.color = $state(this.defaultColor);
        this.scale.set(1.0);
        this.z.set(0.5);
    }

    updatePos(x: number, y: number) {
        this.x.set(x);
        this.y.set(y);
    }
}
