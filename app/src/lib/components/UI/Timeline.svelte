<script lang="ts">
    import { Play, Pause, StepBack, StepForward } from "lucide-svelte";
    import type { Simu } from "$types";

    interface Props {
        simu: Simu
    }
    let { simu }: Props = $props();

    let paused = $state(false);
</script>
<div class="flex shadow-xl justify-between items-center text-gray-200 p-2 fixed bottom-4 left-4 right-4 rounded-lg h-12 bg-black/50">
    Timeline
    (Proposition number: {simu.proposition_counter})
    <div class="flex gap-2 p-2">
        <StepBack strokeWidth={1} class="w-4 h-4" />
        {#if paused}
            <Play strokeWidth={1} class="w-4 h-4" />
        {:else}
            <Pause strokeWidth={1} class="w-4 h-4" />
        {/if}
        <StepForward strokeWidth={1} class="w-4 h-4" />
    </div>
</div>