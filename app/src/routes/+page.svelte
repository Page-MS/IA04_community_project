<script lang="ts">
    import IsoCanvas from "$lib/components/IsoCanvas.svelte";
    import { onDestroy } from "svelte";

    import type { Simu } from "../types";

    let simu: Simu | undefined = $state()

    let error = $state(false);

    const stream = new EventSource("http://localhost:8080/simu-state");
    stream.onmessage = (e) => {
        const data: { data: Simu } = JSON.parse(e.data);
        simu = data.data
        error = false;
    };
    stream.onerror = (e) => {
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
    {#if (!simu || error)}
        <p class="text-white text-2xl animate-pulse">Waiting for simulation data...</p>
    {:else if simu}
        <IsoCanvas {simu} />
    {/if}
</main>
