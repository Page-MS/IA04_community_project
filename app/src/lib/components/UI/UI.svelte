<script lang="ts">
    import { selectionStore } from "$lib/stores/Selection.svelte";
    import { X } from "lucide-svelte";
    import SelectedAgent from "./SelectedAgent.svelte";
    import Timeline from "./Timeline.svelte";
    import SelectedCell from "./SelectedCell.svelte";
    import { fade } from "svelte/transition";
    import GeneralInfo from "./GeneralInfo.svelte";
    import { agentColorMap } from "$lib/stores/AgentInstance.svelte";

    import type { DifferenceMap, Simu } from "$types";

    type Props = {
        simu: Simu;
        diffMap: DifferenceMap;
    };
    let { simu, diffMap }: Props = $props();

    let grid = $derived(simu.env.grid);
</script>

<!-- Top left -->
<GeneralInfo {diffMap} {simu} />

<!-- Bottom row-->
<Timeline {simu} />

<!-- Top right -->
<div
    class={[
        "p-4 flex flex-col gap-4 text-gray-200 fixed top-4 bg-black/50",
        "right-4 w-fit h-fit max-h-3/4 overflow-auto rounded-lg shadow-xl",
    ]}
>
    <div>
        <span class="font-semibold text-lg text-center w-full"
            >{simu.env.day_time_clock.day}
            {simu.env.day_time_clock.phase}
            {simu.env.day_time_clock.hour}h
        </span>
    </div>
    <!-- Agent color legend -->
    <div class="grid grid-cols-2 gap-2 border border-gray-600 p-2 rounded">
        {#each Object.entries(agentColorMap) as [profession, color]}
            <div class="flex items-center gap-2">
                <div
                    class="w-4 h-4 rounded-sm"
                    style="background-color: {color}"
                ></div>
                <div class="capitalize">{profession}</div>
            </div>
        {/each}
        <div>Grille {simu.env.grid.width} x {simu.env.grid.height}</div>
        <div>{simu.env.agents.length} agents</div>
        <span class="font-bold">
            Similarité: {(simu.similarity * 100).toFixed(2)}%
        </span>
    </div>

    {#if selectionStore.selected}
        <span class={["font-semibold text-lg mt-2"]}>
            {selectionStore.getSelectedAgent()?.name ?? "Cell Selection"}
        </span>
        <div
            transition:fade={{ duration: 100 }}
            class={[" flex flex-col gap-4", "overflow-auto border-t pt-2 "]}
        >
            {#if selectionStore.getSelectedAgent()}
                {@const agt = selectionStore.getSelectedAgent()}
                {@const agent = simu.env.agents.find((a) => a.id === agt?.id)}
                {#if agent}
                    <SelectedAgent
                        {agent}
                        pos={grid.agent_positions[agent.id]}
                    />
                {:else}
                    <div class="text-red-500">
                        L'agent {agt?.name} a quitté la simulation
                    </div>
                {/if}
            {:else if selectionStore.getSelectedCell()}
                {@const { x, y } = selectionStore.getSelectedCell()!}
                {@const cell = grid.cells[y][x]}
                <SelectedCell {cell} />
            {/if}
            <button
                class={[
                    "text-gray-200 border border-red-500 rounded w-full",
                    selectionStore.selected
                        ? "opacity-100"
                        : "opacity-0 pointer-events-none",
                    "cursor-pointer hover:bg-red-600 transition-colors",
                    "flex justify-center items-center",
                    "p-2 rounded-lg sticky bottom-0 bg-black",
                ]}
                onclick={() => selectionStore.clear()}
            >
                Annuler la sélection
                <X class="w-4 h-4 inline-block ml-2" />
            </button>
        </div>
    {/if}
</div>
