<script lang="ts">
    import Canvas from "$lib/components/Canvas.svelte";
    import { onDestroy } from "svelte";

    import type { Simu } from "../types";

    let grid: Simu["grid"] = $state({
        width: 0,
        height: 0,
        cells: [],
        agent_positions: {},
    });

    let error = $state(false);

    const stream = new EventSource("http://localhost:8080/simu-state");
    stream.onmessage = (e) => {
        const data: { data: Simu } = JSON.parse(e.data);
        grid = data.data.grid;
        error = false;
    };
    stream.onerror = (e) => {
        console.error("Error receiving simulation data:", e);
        error = true;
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
    {#if grid.width === 0 || grid.height === 0 || error}
        <p class="text-white text-2xl animate-pulse">Waiting for simulation data...</p>
    {:else}
        <div class="flex flex-col gap-4 text-gray-200 h-full">
            <Canvas {grid} />
            <nav>
                <button class="px-4 py-2 bg-gray-500 hover:bg-gray-400 rounded cursor-pointer"
                    onclick={stopSim}
                    >
                    Stop Simulation
                </button>
            </nav>
            <div class="h-full overflow-auto">
                <h2>Position des agents :</h2>
                <ul class="overflow-auto">
                    {#each Object.entries(grid.agent_positions) as [id, pos]}
                        <li>Agent ID: {id}, Position: (x: {pos.x}, y: {pos.y})</li>
                    {/each}
                </ul>
            </div>
        </div>
    {/if}
</main>
