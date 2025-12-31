<script lang="ts">
    import { HTML, Instance } from "@threlte/extras";
    import { AgentInstance } from "$lib/stores/AgentInstance.svelte";
    import { Color } from "three";
    import type { Agent } from "$types";
    import { T } from "@threlte/core";
    import { selectionStore } from "$lib/stores/Selection.svelte";

    interface Props {
        x: number;
        y: number;
        agt: Agent
    }
    let {
        x,  y, agt
    }: Props = $props();

    const instance = new AgentInstance(0, -0, agt);

    let pos = $derived(instance.pos)

    $effect(() => {
      instance.updatePos(x, y);
    })
</script>

<T.Group>
    <Instance
        color={instance.color}
        scale={instance.scale.current}
        onpointerenter={() => {
            instance.color = new Color("red");
            instance.scale.set(1.2);
        }}
        onpointerleave={() => {
            instance.color = instance.defaultColor;
            instance.scale.set(1);
        }}
        onclick={() => {
            selectionStore.selectAgent(agt);
        }}
        position={[pos.x, pos.z, pos.y]} >
    </Instance>

    {#if selectionStore.getSelectedAgent()?.id === agt.id}
        <HTML position={[pos.x, 2, pos.y]} center>
            <div class=" pointer-events-none select-none">
                <span class="w-full text-gray-200 flex text-nowrap">
                    {agt.name} ({x.toFixed(0)}:{y.toFixed(0)})
                </span>
            </div>
        </HTML>
    {/if}
</T.Group>

