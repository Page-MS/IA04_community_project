<script lang="ts">
    import { selectionStore } from "$lib/stores/Selection.svelte";
    import { X } from "lucide-svelte";
    import SelectedAgent from "./SelectedAgent.svelte";
    import Timeline from "./Timeline.svelte";
    import SelectedCell from "./SelectedCell.svelte";
    import type { Simu } from "$types";
    import { fade } from "svelte/transition";

    type Props = {
        grid: Simu["grid"];
    };
    let { grid }: Props = $props();
</script>

{#if selectionStore.selected}
    <div
        transition:fade={{ duration: 100 }}
        class="p-4 flex flex-col gap-4 text-gray-200 fixed top-4 bg-black/50 right-4 w-fit h-fit max-h-3/4 overflow-auto rounded-lg shadow-xl"
    >
        {#if selectionStore.getSelectedAgent()}
            <SelectedAgent
                agent={selectionStore.getSelectedAgent()!}
                pos={grid.agent_positions[
                    selectionStore.getSelectedAgent()!.id
                ]}
            />
        {:else if selectionStore.getSelectedCell()}
            <SelectedCell cell={selectionStore.getSelectedCell()!} />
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

<Timeline />
