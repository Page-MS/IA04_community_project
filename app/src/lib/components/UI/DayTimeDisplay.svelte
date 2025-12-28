<script lang="ts">
    import { agentColorMap } from "$lib/stores/AgentInstance.svelte";
    import type { Simu } from "$types";

    interface Props {
        simu: Simu
    }
    let { simu }: Props = $props();
</script>

<div class="flex flex-col shadow-xl justify-between items-start text-gray-200 p-2 fixed top-4 left-4 rounded-lg h-fit w-fit bg-black/50">
    <div>{simu.env.day_time_clock.day}</div>
    <div>{simu.env.day_time_clock.hour}h</div>
    <div>{simu.env.day_time_clock.phase}</div>
    <br>
    <div>{simu.env.grid.width} x {simu.env.grid.height} grid</div>
    <div>{simu.env.agents.length} agents</div>
    <div>Similarity: {(simu.similarity * 100).toFixed(2)}%</div>


    <!-- Agent color legend -->
    <div>
        {#each Object.entries(agentColorMap) as [profession, color]}
            <div class="flex items-center gap-2">
                <div class="w-4 h-4 rounded-sm" style="background-color: {color}"></div>
                <div class="capitalize">{profession}</div>
            </div>
        {/each}
    </div>
</div>