<script lang="ts">
    import AgentComp from "./Agent.svelte";
    import { T } from "@threlte/core"
    import { Instance, InstancedMesh } from "@threlte/extras"
    import type { Simu } from "$types";

    interface Props {
      env: Simu['env'];
    }
    let {
      env
    }: Props = $props();

    let agts = $derived.by(() => {
      return env.agents.map(agent => {
        const pos = env.grid.agent_positions[agent.id];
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
      color={'black'}
      position={[env.grid.width/2, -0.2, env.grid.height/2]} >
    </Instance>
    <!-- Agents-->
    {#each agts as {x, y, agt} (agt.id)}
      <AgentComp {x} {y} {agt} />
    {/each}
</InstancedMesh>
