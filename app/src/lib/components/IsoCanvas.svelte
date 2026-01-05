<script lang="ts">
    import { Canvas } from '@threlte/core'
    import Scene from './Scene.svelte'
    import UI from "./UI/UI.svelte";
    import type { DifferenceMap, Simu } from "$types";

    type Props = {
        simu: Simu
        diffMap: DifferenceMap;
        history?: Simu[]
    }
    let {
        simu,
        history,
        diffMap
    }: Props = $props();
</script>

<Canvas>
    <Scene {simu}/>
</Canvas>

<UI {simu} {diffMap} />
