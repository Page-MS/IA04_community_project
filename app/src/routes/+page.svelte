<script lang="ts">
    import IsoCanvas from "$lib/components/IsoCanvas.svelte";
    import SimulationConfigModal from "$lib/components/SimulationConfigModal.svelte";
    import { onDestroy } from "svelte";
    import { simulationModal } from "$lib/stores/SimulationModal.svelte";
    import { createSimulation } from "$lib/api/simulationAPI";
    import { Settings } from "lucide-svelte";

    import type { DifferenceMap, Simu, SimulationParams } from "$types";
    import { selectionStore } from "$lib/stores/Selection.svelte";
    import { SvelteMap } from "svelte/reactivity";

    const maxHistory = 100;

    let simu: Simu | undefined = $state()
    let history: Simu[] = $state([])

    let diffMap: DifferenceMap = $state(new SvelteMap());


    let error = $state(false);

    const stream = new EventSource("http://localhost:8080/simu-state");

    // Entry point for simulation updates
    stream.onmessage = (e) => {
        const data: { data: Simu } = JSON.parse(e.data);
        error = false;
        if (data.data.state === "paused") {
            simu = data.data;
            return;
        }

        if (data.data.step === 0) {
            history = [];
            selectionStore.clear();
            diffMap.clear();
        }

        if (history.length > maxHistory) {
            history.shift();
        }

        // Update history and diff map
        if (history.at(-1)?.step !== data.data.step) {
            history.push(data.data);

            // Buildings diff
            const prevBuildings = $state.snapshot(history.at(-2)?.env.buildings ?? []);
            const currBuildings = $state.snapshot(history.at(-1)?.env.buildings ?? []);

            const createdBuildings = currBuildings.filter(
                (curr) => !prevBuildings.some((prev) => prev.Position.x === curr.Position.x && prev.Position.y === curr.Position.y)
            );
            const destroyedBuildings = prevBuildings.filter(
                (prev) => !currBuildings.some((curr) => curr.Position.x === prev.Position.x && curr.Position.y === prev.Position.y)
            );

            // Agents diff
            const prevAgents = $state.snapshot(history.at(-2)?.env.agents ?? []);
            const currAgents = $state.snapshot(history.at(-1)?.env.agents ?? []);
            const newAgents = currAgents.filter(
                (curr) => !prevAgents.some((prev) => prev.id === curr.id)
            );
            const leavingAgents = prevAgents.filter(
                (prev) => !currAgents.some((curr) => curr.id === prev.id)
            );


            diffMap.set(data.data.step, {
                createdBuildings: createdBuildings.length ? createdBuildings : undefined,
                destroyedBuildings: destroyedBuildings.length ? destroyedBuildings : undefined,
                newAgents: newAgents.length ? newAgents : undefined,
                leavingAgents: leavingAgents.length ? leavingAgents : undefined,
            });
        }

        simu = data.data;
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
            <IsoCanvas {history} {diffMap} {simu} />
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
        <span class="hidden sm:inline text-sm font-medium">Configurer</span>
    </button>

    <!-- Simulation Config Modal -->
    <SimulationConfigModal
        isOpen={simulationModal.isOpen}
        onClose={() => simulationModal.close()}
        onSubmit={handleCreateSimulation}
    />
</main>
