<script lang="ts">
    import type { Agent } from "$types";

    type Props = {
        agent: Agent;
        pos: { x: number; y: number };
    };
    let { agent, pos }: Props = $props();
</script>

<div class="">
    <div><strong>Name:</strong> {agent.name}</div>
    <div><strong>ID:</strong> {agent.id}</div>
    <div>
        <strong>Position:</strong> ({pos.x.toFixed(2)}, {pos.y.toFixed(2)})
    </div>
    <div><strong>Traits:</strong></div>
    <ul class="">
        {#each agent.traits as trait (trait)}
            <li class="ml-4">{trait}</li>
        {/each}
    </ul>
</div>
