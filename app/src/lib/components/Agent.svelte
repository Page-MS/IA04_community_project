<script lang="ts">
    import { HTML, Instance } from "@threlte/extras";
    import { AgentInstance } from "$lib/stores/AgentInstance.svelte";
    import type { Agent } from "$types";

    interface Props {
        x: number;
        y: number;
        agt: Agent
    }
    let {
        x,  y, agt
    }: Props = $props();

    const instance = new AgentInstance(0, 0, agt);

    let pos = $derived(instance.pos)

    $effect(() => {
      instance.updatePos(x, y);
    })
</script>

<HTML position={[pos.x, 2, pos.y]} center>
    <div class=" pointer-events-none">
        <span class="w-full text-gray-200 flex text-nowrap">
            {agt.name} ({x.toFixed(0)}:{y.toFixed(0)})
        </span>
    </div>
</HTML>
<Instance
    position={[pos.x, .8, pos.y]} >
</Instance>
