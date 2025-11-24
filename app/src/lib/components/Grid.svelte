<script lang="ts">
    import { T } from "@threlte/core";
    import { InstancedMesh, Instance } from "@threlte/extras";
    import CellInstance from "$lib/stores/CellInstance.svelte";
    import { Color } from "three";
    import { selectionStore } from "$lib/stores/Selection.svelte";
    import type { Simu } from "$types";

    interface Props {
        grid: Simu['grid']
    }
    let {
        grid
    }: Props = $props();

    let limit = $derived(grid.width * grid.height)

    let size = $derived(grid.width);
    const gap = 1;
    const startColor = new Color('hotpink')
    const startColorOdd = new Color('pink')
    const endColor = new Color('yellow')

    const cells = $derived.by(() => {
        const results: CellInstance[] = []
        for (let i = 0; i < limit; i += 1) {
            const x = (i % size) * gap
            const z = Math.floor(i / size) * gap
            const color = i % 2 === 0 ? startColor : startColorOdd
            results.push(new CellInstance(color, endColor, x, z))
        }
        return results
    })

</script>
<!-- Grid-->
<InstancedMesh>
    <T.BoxGeometry args={[1, 0.5, 1]} />
    <T.MeshPhongMaterial color={'hotpink'} />
    {#each cells as instance}
        <Instance
            position.x={instance.x}
            position.y={instance.y.current}
            position.z={instance.z}
            color={instance.color}
            onpointerenter={() => {
                instance.y.set(.2)
            }}
            onpointerleave={() => {
                instance.y.set(0)
            }}
            onclick={() => {
                selectionStore.selectCell(grid.cells[instance.z / gap][instance.x / gap]);
            }}
        >
        </Instance>
    {/each}
</InstancedMesh>
