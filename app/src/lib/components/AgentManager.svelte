<script lang="ts">
    import AgentComp from "./Agent.svelte";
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
        const pos = grid.agent_positions[agent.Id];
        return {
          x: pos.x,
          y: pos.y,
          agt: agent
        };
      });
    })
</script>

<!-- Agents-->
{#each agts as agent (agent.agt.Id)}
    <AgentComp x={agent.x} y={agent.y} agt={agent.agt} />
{/each}
