<script lang="ts">
    import type { DifferenceMap, Simu } from "$types";
    import { fade } from "svelte/transition";
    import Propositions from "./Propositions.svelte";

    interface Props {
        simu: Simu;
        diffMap: DifferenceMap;
    }
    let { simu, diffMap }: Props = $props();

    let selectedStep: number | null = $state(null);
</script>

<div
    class={[
        "flex flex-col shadow-xl justify-between items-start",
        "text-gray-200 p-2 fixed top-4 left-4 bottom-4 rounded-lg w-fit bg-black/50",
    ]}
>
    <!-- Propositions section -->
    <div class="mt-2 w-full">
        <Propositions propositions={simu.propositions ?? []} />
    </div>

    <div
        class={[
            "h-full overflow-auto mt-1 text-xs flex flex-col gap-1",
            "w-full",
        ]}
    >
        <div class="text-sm font-semibold text-gray-300 mb-1">
            Step {simu.step}
        </div>
        {#each diffMap
            .entries()
            .toArray()
            .filter(([, value]) => value.createdBuildings || value.destroyedBuildings || value.newAgents || value.leavingAgents)
            .sort((a, b) => b[0] - a[0]) as [key, value] (key)}
            <button
                in:fade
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
        {#if stepData}
            <div
                class={[
                    "mt-2 overflow-auto min-h-40 max-h-60 w-full p-2 bg-black/70 rounded-lg",
                    "text-xs flex flex-col",
                ]}
            >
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
                        <div class="text-gray-400">Destroyed Buildings:</div>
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
                                Gêne : {agent.annoyance_level?.toFixed(2)}
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>
        {/if}
    {/if}
</div>
