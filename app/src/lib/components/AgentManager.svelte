<script lang="ts">
    import AgentComp from "./Agent.svelte";
    import { T } from "@threlte/core"
    import { InstancedMesh } from "@threlte/extras"
    import type { Agent, Simu } from "$types";

    interface Props {
      agents: Agent[];
      grid: Simu['grid']
    }
    let {
      agents,
      grid
    }: Props = $props();

    let agts = $derived.by(() => {
      return agents.map(agent => {
        const pos = grid.agent_positions[agent.id];
        return {
          x: pos.x,
          y: pos.y,
          agt: agent
        };
      }).filter(Boolean);
    })
</script>

<InstancedMesh>
    <T.BoxGeometry args={[.5, 0.5, .5]} />
    <T.MeshBasicMaterial color={'black'} />
    <!-- Agents-->
    {#each agts as agent (agent.agt.id)}
        <AgentComp x={agent.x} y={agent.y} agt={agent.agt} />
    {/each}
</InstancedMesh>
