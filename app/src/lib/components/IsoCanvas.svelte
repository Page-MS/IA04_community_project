<script lang="ts">
    import { Canvas } from '@threlte/core'
    import Scene from './Scene.svelte'
    import UI from "./UI/UI.svelte";
    import type { Simu } from "$types";

    type Props = {
        simu: Simu
        history?: Simu[]
    }
    let {
        simu,
        history,
    }: Props = $props();
</script>

<Canvas>
    <Scene {simu}/>
</Canvas>

<UI {simu} />
