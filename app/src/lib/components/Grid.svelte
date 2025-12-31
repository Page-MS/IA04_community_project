<script lang="ts">
    import { T } from "@threlte/core";
    import { InstancedMesh, Instance } from "@threlte/extras";
    import CellInstance from "$lib/stores/CellInstance.svelte";
    import { Color } from "three";
    import { selectionStore } from "$lib/stores/Selection.svelte";
    import type { Simu } from "$types";
    import Factory from "$lib/3D/Factory.svelte";
    import School from "$lib/3D/School.svelte";
    import Smolhouse from "$lib/3D/Smolhouse.svelte";
    import Tree from "$lib/3D/Tree.svelte";

    interface Props {
        grid: Simu["env"]["grid"];
    }
    let { grid }: Props = $props();

    let limit = $derived(grid.width * grid.height);

    let size = $derived(grid.width);
    const gap = 1;
    const startColor = new Color("hotpink");
    const startColorOdd = new Color("pink");
    const endColor = new Color("yellow");

    const cells = $derived.by(() => {
        const results: CellInstance[] = [];
        for (let i = 0; i < limit; i += 1) {
            const x = (i % size) * gap;
            const z = Math.floor(i / size) * gap;
            const color = (x + z) % 2 === 0 ? startColor : startColorOdd;
            results.push(new CellInstance(color, endColor, x, z));
        }
        return results;
    });
</script>

<!-- Grid-->
<InstancedMesh count={cells.length}>
    <T.BoxGeometry args={[1, 0.2, 1]} />
    <T.MeshPhongMaterial color={"hotpink"} />
    {#each cells as instance}
        {#if grid.cells[instance.z][instance.x].building?.Type === "Factory"}
            <T.Group position={[instance.x, 0.45, instance.z]}>
                <Factory rotation={[0, Math.PI, 0]} scale={0.2} />
            </T.Group>
        {:else if grid.cells[instance.z][instance.x].building?.Type === "School"}
            <T.Group position={[instance.x, 0.25, instance.z - 0.1]}>
                <School rotation={[0, -(Math.PI / 2), 0]} scale={0.2} />
            </T.Group>
        {:else if grid.cells[instance.z][instance.x].building?.Type === "Home"}
            <T.Group position={[instance.x, 0.25, instance.z]}>
                <Smolhouse scale={[0.3, 0.2, 0.3]} rotation={[0, Math.PI, 0]} />
            </T.Group>
        {:else if grid.cells[instance.z][instance.x].building?.Type === "Tree"}
            {@const scale = Math.random() * 0.05 + 0.1}
            {@const rotationY = Math.random() * Math.PI * 2}
            <T.Group position={[instance.x, 0.25, instance.z]}>
                <Tree {scale} rotation={[0, rotationY, 0]} />
            </T.Group>
        {:else if grid.cells[instance.z][instance.x].building}
            <!-- Generic building representation -->
            <T.Group position={[instance.x, 0.6, instance.z]}>
                <T.Mesh>
                    <T.ConeGeometry args={[0.4, 0.9, 4]} />
                    <T.MeshStandardMaterial color="gray" />
                </T.Mesh>
            </T.Group>
        {/if}
        <Instance
            position.x={instance.x}
            position.y={instance.y.current + 0.1}
            position.z={instance.z}
            color={instance.color}
            onpointerenter={() => {
                instance.y.set(0.2);
            }}
            onpointerleave={() => {
                instance.y.set(0);
            }}
            onclick={() => {
                selectionStore.selectCell(
                    grid.cells[instance.z / gap][instance.x / gap],
                );
            }}
        ></Instance>
    {/each}
</InstancedMesh>
