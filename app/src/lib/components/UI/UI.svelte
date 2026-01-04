<script lang="ts">
    import { selectionStore } from "$lib/stores/Selection.svelte";
    import { X } from "lucide-svelte";
    import SelectedAgent from "./SelectedAgent.svelte";
    import Timeline from "./Timeline.svelte";
    import SelectedCell from "./SelectedCell.svelte";
    import { fade } from "svelte/transition";
    import GeneralInfo from "./GeneralInfo.svelte";

    import type { DifferenceMap, Simu } from "$types";

    type Props = {
        simu: Simu;
        diffMap: DifferenceMap;
    };
    let { simu, diffMap }: Props = $props();

    let grid = $derived(simu.env.grid)
</script>

<!-- Top left -->
<GeneralInfo {diffMap} {simu} />

<!-- Bottom row-->
<Timeline {simu} />

<!-- Top right -->
{#if selectionStore.selected}
    <div
        transition:fade={{ duration: 100 }}
        class={[
            "p-4 flex flex-col gap-4 text-gray-200 fixed top-4 bg-black/50",
            "right-4 w-fit h-fit max-h-3/4 overflow-auto rounded-lg shadow-xl"
        ]}
    >
        {#if selectionStore.getSelectedAgent()}
            {@const agt = selectionStore.getSelectedAgent()}
            {@const agent = simu.env.agents.find(a => a.id === agt?.id)}
            {#if agent}
                <SelectedAgent
                    agent={agent}
                    pos={grid.agent_positions[agent.id]}
                />
            {:else}
                <div class="text-red-500">L'agent {agt?.name} a quitté la simulation</div>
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
            Clear Selection
            <X class="w-4 h-4 inline-block ml-2" />
        </button>
    </div>
{/if}

