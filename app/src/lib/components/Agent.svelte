<script lang="ts">
    import { T } from "@threlte/core";
    import { HTML } from "@threlte/extras";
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
            {agt.Name} ({x.toFixed(0)}:{y.toFixed(0)})
        </span>
    </div>
</HTML>
<T.PointLight color={'white'} intensity={5} position={[pos.x, 2, pos.y]} />
<T.Mesh position={[pos.x, .8, pos.y]} >
    <T.CapsuleGeometry args={[.5, 1, 16, 16]} />
    <T.MeshPhongMaterial color={'black'} />
</T.Mesh>
