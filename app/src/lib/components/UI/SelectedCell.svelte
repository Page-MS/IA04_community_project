<script lang="ts">
    import type { Cell } from "$types";

    interface Props {
        cell: Cell
    }
    let {
        cell
    }: Props = $props();
</script>

<div class="">
    <div><strong>Cell Position:</strong> ({cell.x}, {cell.y})</div>
    {#if cell.building}
        <div><strong>Building:</strong> {cell.building.Type}</div>
    {/if}
    {#if cell.agents_on_cell && cell.agents_on_cell.length > 0}
        {@const agents = cell.agents_on_cell.toSorted((a, b) => a.id.localeCompare(b.id))}
        <div><strong>Agents on Cell:</strong></div>
        <ul class="">
            {#each agents as agent (agent.id)}
                <li class="ml-4">{agent.name} (ID: {agent.id})</li>
            {/each}
        </ul>
    {/if}
</div>
