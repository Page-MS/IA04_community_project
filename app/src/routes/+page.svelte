<script lang="ts">
    import IsoCanvas from "$lib/components/IsoCanvas.svelte";
    import SimulationConfigModal from "$lib/components/SimulationConfigModal.svelte";
    import { onDestroy } from "svelte";
    import { simulationModal } from "$lib/stores/SimulationModal.svelte";
    import { createSimulation } from "$lib/api/simulationAPI";
    import { Settings } from "lucide-svelte";

    import type { Simu, SimulationParams } from "$types";
    import { selectionStore } from "$lib/stores/Selection.svelte";

    let simu: Simu | undefined = $state()
    let history: Simu[] = $state([])

    let error = $state(false);

    const stream = new EventSource("http://localhost:8080/simu-state");
    stream.onmessage = (e) => {
        const data: { data: Simu } = JSON.parse(e.data);

        if (data.data.step === 0) {
            history = [];
            selectionStore.clear();
        }

        if (history.at(-1)?.step !== data.data.step) {
            history.push(data.data);
        }

        simu = data.data
        error = false;
    };
    stream.onerror = (e) => {
        error = true;
    };

    if (import.meta.hot) {
        import.meta.hot.accept();
        import.meta.hot.dispose(() => {
            stream.close();
        });
    }
    onDestroy(() => {
        stream.close();
    });

    async function handleCreateSimulation(params: SimulationParams) {
        await createSimulation(params);
        simulationModal.close();
    }
</script>

<main class="h-screen w-screen bg-gray-800 flex items-center justify-center relative">
    {#if (!simu || error)}
        <p class="text-white text-2xl animate-pulse">Waiting for simulation data...</p>
    {:else if simu}
        {#key simu.step === 0}
            <IsoCanvas {history} {simu} />
        {/key}
    {/if}

    <!-- Configuration Button -->
    <button
        onclick={() => simulationModal.open()}
        class={["absolute top-4 translate-x-1/2 right-1/2 p-3 bg-black/50 ",
            "text-gray-200 rounded-lg hover:bg-black/70 transition-colors shadow-lg ",
            "flex items-center gap-2 border border-gray-700/50",
            "cursor-pointer"
        ]}
        title="Configure simulation"
    >
        <Settings class="w-5 h-5" />
        <span class="hidden sm:inline text-sm font-medium">Configure</span>
    </button>

    <!-- Simulation Config Modal -->
    <SimulationConfigModal
        isOpen={simulationModal.isOpen}
        onClose={() => simulationModal.close()}
        onSubmit={handleCreateSimulation}
    />
</main>
