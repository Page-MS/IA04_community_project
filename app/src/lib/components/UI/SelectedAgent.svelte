<script lang="ts">
    import type { Agent } from "$types";

    type Props = {
        agent: Agent;
        pos: { x: number; y: number };
    };
    let { agent, pos }: Props = $props();
</script>

<div class="">
    <div><strong>Nom:</strong> {agent.name}</div>
    <div><strong>ID:</strong> {agent.id}</div>
    <div><strong>Profession:</strong> {agent.profession}</div>
    <div>
        <strong>Niveau de gêne:</strong> { !isNaN(Number(agent.annoyance_level)) ? Number(agent.annoyance_level).toFixed(2) : 0}</div>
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
