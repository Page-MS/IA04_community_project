<script lang="ts">
    import { Canvas } from '@threlte/core'
    import Scene from './Scene.svelte'
    import type { Simu } from "$types";
    import UI from "./UI/UI.svelte";

    type Props = {
        grid: Simu['grid']
        simu: Simu
    }
    let {
        grid,
        simu
    }: Props = $props();


</script>

<Canvas>
    <Scene {simu} {grid}/>
</Canvas>

<UI {grid} />
