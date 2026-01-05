<script lang="ts">
    import type { PropositionTurn } from "$types";
    import { ChevronDown, ChevronUp, Building2, AlertTriangle, CheckCircle } from "lucide-svelte";
    import { fade } from "svelte/transition";

    interface Props {
        propositions: PropositionTurn[];
    }
    let { propositions }: Props = $props();

    let expandedId: number | null = $state(null);

    // Show propositions in reverse order (most recent first)
    let sortedPropositions = $derived(
        [...propositions].reverse()
    );

    function toggleExpand(id: number) {
        expandedId = expandedId === id ? null : id;
    }

    function getBuildingTypeLabel(type: string): string {
        const labels: Record<string, string> = {
            'school': '🏫 École',
            'hospital': '🏥 Hôpital',
            'factory': '🏭 Usine',
            'home': '🏠 Maison',
        };
        return labels[type?.toLowerCase()] || type || 'Bâtiment';
    }
</script>

<div class="flex flex-col gap-2">
    <div class="text-sm font-semibold text-gray-300 mb-1">
        Propositions ({propositions.length})
    </div>

    {#if propositions.length === 0}
        <div class="text-xs text-gray-500 italic">Aucune proposition pour le moment</div>
    {:else}
        <div class="flex flex-col gap-1 max-h-60 overflow-auto">
            {#each sortedPropositions as turn (turn.proposition.id)}
                {@const prop = turn.proposition}
                {@const hasObjections = turn.objections && turn.objections.length > 0}
                {@const isExpanded = expandedId === prop.id}

                <button
                    in:fade
                    class={[
                        "text-left p-2 rounded-md transition-colors text-xs",
                        hasObjections 
                            ? "bg-yellow-900/40 hover:bg-yellow-900/60 border border-yellow-700/50" 
                            : "bg-green-900/40 hover:bg-green-900/60 border border-green-700/50",
                    ]}
                    onclick={() => toggleExpand(prop.id)}
                >
                    <div class="flex items-center justify-between gap-2">
                        <div class="flex items-center gap-2">
                            {#if hasObjections}
                                <AlertTriangle class="w-3 h-3 text-yellow-400" />
                            {:else}
                                <CheckCircle class="w-3 h-3 text-green-400" />
                            {/if}
                            <span class="font-medium">
                                #{prop.id} - {getBuildingTypeLabel(prop.building_type?.Type)}
                            </span>
                        </div>
                        <div class="flex items-center gap-1">
                            <span class="text-gray-400">
                                ({prop.coords?.x}, {prop.coords?.y})
                            </span>
                            {#if hasObjections}
                                {#if isExpanded}
                                    <ChevronUp class="w-3 h-3" />
                                {:else}
                                    <ChevronDown class="w-3 h-3" />
                                {/if}
                            {/if}
                        </div>
                    </div>

                    {#if hasObjections && isExpanded}
                        <div class="mt-2 pl-4 border-l-2 border-yellow-600/50">
                            <div class="text-yellow-300 mb-1">
                                {turn.objections.length} objection{turn.objections.length > 1 ? 's' : ''}:
                            </div>
                            {#each turn.objections as objection, idx}
                                <div class="mb-2 p-1 bg-black/30 rounded text-gray-300">
                                    <div class="flex items-center gap-1">
                                        <span class="text-yellow-400">→</span>
                                        <span>Agent: {objection.agent_id}</span>
                                    </div>
                                    {#if objection.proposition_nouvelle}
                                        <div class="pl-3 mt-1 text-gray-400">
                                            Alternative proposée: 
                                            {getBuildingTypeLabel(objection.proposition_nouvelle.building_type?.Type)}
                                            à ({objection.proposition_nouvelle.coords?.x}, {objection.proposition_nouvelle.coords?.y})
                                        </div>
                                    {/if}
                                    {#if objection.proposition_initiale}
                                        <div class="pl-3 mt-1 text-gray-400">
                                            Proposition initiale: 
                                            {getBuildingTypeLabel(objection.proposition_initiale.building_type?.Type)}
                                            à ({objection.proposition_initiale.coords?.x}, {objection.proposition_initiale.coords?.y})
                                        </div>
                                    {/if}
                                </div>
                            {/each}
                        </div>
                    {/if}
                </button>
            {/each}
        </div>
    {/if}
</div>
