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
    <div><strong>Agents on Cell:</strong></div>
    {#if cell.agents_on_cell && cell.agents_on_cell.length > 0}
        <ul class="">
            {#each cell.agents_on_cell as agent (agent.id)}
                <li class="ml-4">{agent.name} (ID: {agent.id})</li>
            {/each}
        </ul>
    {:else}
        <div>No agents on this cell.</div>
    {/if}
</div>
