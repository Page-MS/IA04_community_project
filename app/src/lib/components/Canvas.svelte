<script lang="ts">
    import type { Simu } from "$types";
    import { onMount } from "svelte";

    interface Props {
        grid: Simu["grid"];
    }
    let { grid }: Props = $props();

    let canvas: HTMLCanvasElement = $state()!;
    let ctx: CanvasRenderingContext2D = $state()!;
    const cellSize = 30;

    // --- Dessin de la grille ---
    function draw() {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        for (let y = 0; y < grid.height; y++) {
            for (let x = 0; x < grid.width; x++) {
                const cell = grid.cells[y][x];
                ctx.fillStyle = "white";
                if (cell.building) {
                    ctx.fillStyle = "gray";
                    ctx.fillRect(x * cellSize, y * cellSize, cellSize, cellSize);
                    ctx.fillStyle = "white";
                    ctx.textAlign = "center";
                    ctx.fillText(cell.building?.Type, x * cellSize + cellSize / 2, y * cellSize + cellSize / 3);
                }
            }
        }

        for (const [id, pos] of Object.entries(grid.agent_positions)) {
            ctx.fillStyle = "blue";
            ctx.beginPath();
            ctx.arc(
                pos.x * cellSize + cellSize / 2,
                pos.y * cellSize + cellSize / 2,
                cellSize / 4,
                0,
                Math.PI * 2
            );
            ctx.fill();
            ctx.fillStyle = "white";
            ctx.textAlign = "center";
            ctx.fillText(id.toString(), pos.x * cellSize + cellSize / 2, pos.y * cellSize + cellSize);
        }
        
        requestAnimationFrame(draw);
    }

    onMount(() => {
        ctx = canvas.getContext("2d")!;
        requestAnimationFrame(draw);
    });
</script>

<canvas
    bind:this={canvas}
    width={grid.width * cellSize}
    height={grid.height * cellSize}
    class="block mx-auto my-0 bg-gray-900"
></canvas>