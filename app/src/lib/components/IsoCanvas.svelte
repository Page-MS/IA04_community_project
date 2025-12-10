<script lang="ts">
    import { Canvas } from '@threlte/core'
    import Scene from './Scene.svelte'
    import type { Simu } from "$types";
    import UI from "./UI/UI.svelte";

    type Props = {
        simu: Simu
    }
    let {
        simu
    }: Props = $props();


</script>

<Canvas>
    <Scene {simu}/>
</Canvas>

<UI {simu} />
