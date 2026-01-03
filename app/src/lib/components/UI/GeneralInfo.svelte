<script lang="ts">
    import { agentColorMap } from "$lib/stores/AgentInstance.svelte";
    import type { DifferenceMap, Simu } from "$types";

    interface Props {
        simu: Simu;
        diffMap: DifferenceMap;
    }
    let { simu, diffMap }: Props = $props();

    $inspect(diffMap);

    let selectedStep: number | null = $state(null);
</script>

<div
    class={[
        "flex flex-col shadow-xl justify-between items-start",
        "text-gray-200 p-2 fixed top-4 left-4 bottom-20 rounded-lg w-fit bg-black/50",
    ]}
>
    <div>{simu.env.day_time_clock.day}</div>
    <div>{simu.env.day_time_clock.hour}h</div>
    <div>{simu.env.day_time_clock.phase}</div>
    <br />
    <div>{simu.env.grid.width} x {simu.env.grid.height} grid</div>
    <div>{simu.env.agents.length} agents</div>
    <div>Similarity: {(simu.similarity * 100).toFixed(2)}%</div>

    <!-- Agent color legend -->
    <div>
        {#each Object.entries(agentColorMap) as [profession, color]}
            <div class="flex items-center gap-2">
                <div
                    class="w-4 h-4 rounded-sm"
                    style="background-color: {color}"
                ></div>
                <div class="capitalize">{profession}</div>
            </div>
        {/each}
    </div>

    <div
        class="h-full overflow-auto mt-1 text-xs flex flex-col items-start gap-1"
    >
        {#each diffMap
            .entries()
            .toArray()
            .filter(([, value]) => value.createdBuildings || value.destroyedBuildings || value.newAgents || value.leavingAgents)
            .sort((a, b) => b[0] - a[0]) as [key, value]}
            <button
                class="py-1 border-b border-gray-600"
                onclick={() => {
                    selectedStep = key === selectedStep ? null : key;
                }}
            >
                <div class="font-semibold text-gray-300">Step {key}</div>
                {#if value.createdBuildings?.length}
                    <div>
                        Created Buildings: {value.createdBuildings.length}
                    </div>
                {/if}
                {#if value.destroyedBuildings?.length}
                    <div>
                        Destroyed Buildings: {value.destroyedBuildings.length}
                    </div>
                {/if}
                {#if value.newAgents?.length}
                    <div>New Agents: {value.newAgents.length}</div>
                {/if}
                {#if value.leavingAgents?.length}
                    <div>Leaving Agents: {value.leavingAgents.length}</div>
                {/if}
            </button>
        {/each}
    </div>

    {#if selectedStep !== null}
        {@const stepData = diffMap.get(selectedStep)}
        <div class="mt-2 overflow-auto min-h-40 max-h-60 w-full p-2 bg-black/70 rounded-lg">
            {#if stepData}
                <div class="text-xs">
                    <div class="font-semibold mb-1">
                        Details for Step {selectedStep}
                    </div>

                    {#if stepData.createdBuildings?.length}
                        <div class="mb-1">
                            <div class="text-gray-400">Created Buildings:</div>
                            {#each stepData.createdBuildings as building}
                                <div class="pl-2">
                                    - {building.Type ??
                                        building.Id ??
                                        JSON.stringify(building)}
                                </div>
                            {/each}
                        </div>
                    {/if}

                    {#if stepData.destroyedBuildings?.length}
                        <div class="mb-1">
                            <div class="text-gray-400">
                                Destroyed Buildings:
                            </div>
                            {#each stepData.destroyedBuildings as building}
                                <div class="pl-2">
                                    - {building.Type ??
                                        building.Id ??
                                        JSON.stringify(building)}
                                </div>
                            {/each}
                        </div>
                    {/if}

                    {#if stepData.newAgents?.length}
                        <div class="mb-1">
                            <div class="text-gray-400">New Agents:</div>
                            {#each stepData.newAgents as agent}
                                <div class="pl-2">
                                    - {agent.name ??
                                        agent.profession ??
                                        agent.id ??
                                        JSON.stringify(agent)}
                                </div>
                            {/each}
                        </div>
                    {/if}

                    {#if stepData.leavingAgents?.length}
                        <div class="mb-1">
                            <div class="text-gray-400">Leaving Agents:</div>
                            {#each stepData.leavingAgents as agent}
                                <div class="pl-2">
                                    - {agent.name ??
                                        agent.profession ??
                                        agent.id ??
                                        JSON.stringify(agent)}
                                </div>
                                <div>
                                    {agent.traits?.join(", ")}
                                </div>
                                <div>
                                    {agent.mood}
                                </div>
                                <div>
                                    {agent.annoyance_level}
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            {/if}
        </div>
    {/if}
</div>
