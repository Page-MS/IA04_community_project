<script lang="ts">
    import { Play, Pause, StepBack, StepForward } from "lucide-svelte";
    import type { Simu } from "$types";

    interface Props {
        simu: Simu
    }
    let { simu }: Props = $props();

    let paused = $state(false);

    async function onclickPlayPause() {
        if (paused) {
            await fetch('http://localhost:8080/resume', { method: 'POST' });
            paused = false;
        } else {
            await fetch('http://localhost:8080/pause', { method: 'POST' });
            paused = true;
        }
    }

</script>
<div class="flex shadow-xl justify-between items-center text-gray-400 p-2 fixed bottom-4 left-4 right-4 rounded-lg h-12 bg-black/50">
    Timeline
    (Step: {simu.step})
    (Proposition number: {simu.proposition_counter})
    <div class="flex gap-2 p-2">
        <StepBack strokeWidth={1} class="w-8 h-8" />
        <button class="cursor-pointer hover:text-white transition-colors duration-150" onclick={onclickPlayPause}>
            {#if paused}
                <Play strokeWidth={1} class="w-8 h-8" />
            {:else}
                <Pause strokeWidth={1} class="w-8 h-8" />
            {/if}
        </button>
        <StepForward strokeWidth={1} class="w-8 h-8" />
    </div>
</div>