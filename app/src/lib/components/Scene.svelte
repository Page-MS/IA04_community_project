<script lang="ts">
    import { T } from "@threlte/core";
    import { OrbitControls, Stars, interactivity } from "@threlte/extras";
    import Agent from "./Agent.svelte";
    import type { Simu } from "$types";
    import Grid from "./Grid.svelte";
    import AgentManager from "./AgentManager.svelte";

    type Props = {
        grid: Simu["grid"];
        simu: Simu;
    };
    let { grid, simu }: Props = $props();

    interactivity({
        filter(items) {
            // only report the first intersection
            return items.slice(0, 1)
        }
    })
</script>


{#if grid.height && grid.width}
    <Stars />
    <T.PerspectiveCamera
        makeDefault
        fov={70}
        position={[20, 20, 20]}
        oncreate={(ref) => {
            ref.lookAt(grid.width/2, 0, grid.height/2);
        }}
    >
        <OrbitControls target={[grid.width/2, 0, grid.height/2]} />
    </T.PerspectiveCamera>
{/if}

<T.DirectionalLight position={[0, 10, 10]} />

<!-- Agents -->
<AgentManager grid={grid} agents={simu.agents} />

<!-- Grid -->
<Grid {grid} />

<T.PointLight position={[0, 2, 0]} color='#FFFFFF' intensity={20} />
<T.PointLight position={[grid.width, 2, 0]} color='#FFFFFF' intensity={20} />
<T.PointLight position={[0, 2, grid.height]} color='#FFFFFF' intensity={20} />
<T.PointLight position={[grid.width, 2, grid.height]} color='#FFFFFF' intensity={20} />

