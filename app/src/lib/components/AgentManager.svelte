<script lang="ts">
    import AgentComp from "./Agent.svelte";
    import { T } from "@threlte/core"
    import { Instance, InstancedMesh } from "@threlte/extras"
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
        if (!pos) {
          return null;
        }
        return {
          x: pos.x,
          y: pos.y,
          agt: agent
        };
      }).filter(a => a !== null)!;
    })
</script>

<InstancedMesh>
    <T.BoxGeometry args={[.5, .5, .5]} />
    <T.MeshStandardMaterial />
    
    <!-- Dummy to trigger render on each side, its a weird issue-->
    <Instance
      position={[grid.width/2, -1, grid.height/2]} >
    </Instance>
    <!-- Agents-->
    {#each agts as {x, y, agt} (agt.id)}
      <AgentComp {x} {y} {agt} />
    {/each}
</InstancedMesh>
