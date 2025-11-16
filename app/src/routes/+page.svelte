<script lang="ts">
    import Canvas from "$lib/components/Canvas.svelte";
    import { onDestroy } from "svelte";

    import type { Simu } from "../types";

    let grid: Simu["grid"] = $state({
        width: 0,
        height: 0,
        cells: [],
    });

    const stream = new EventSource("http://localhost:8080/simu-state");
    stream.onmessage = (e) => {
        const data: { data: Simu } = JSON.parse(e.data);
        grid = data.data.grid;
    };

    async function stopSim() {
        await fetch("http://localhost:8080/stop", {
            method: "POST",
        });
    }

    if (import.meta.hot) {
        import.meta.hot.accept();
        import.meta.hot.dispose(() => {
            stream.close();
        });
    }
    onDestroy(() => {
        stream.close();
    });
</script>

<main class="h-screen w-screen bg-gray-800 flex items-center justify-center">
    {#if grid.width === 0 || grid.height === 0}
        <p class="text-white text-2xl">Waiting for simulation data...</p>
    {:else}
        <div class="flex flex-col gap-4">
            <Canvas {grid} />
            <nav>
                <button class="px-4 py-2 bg-gray-500 hover:bg-gray-400 rounded cursor-pointer"
                    onclick={stopSim}
                    >
                    Stop Simulation
                </button>
            </nav>
        </div>
    {/if}
</main>
