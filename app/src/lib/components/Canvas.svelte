<script lang="ts">
    import type { Simu } from "$types";

    interface Props {
        grid: Simu["grid"];
    }
    let { grid }: Props = $props();

    let canvas: HTMLCanvasElement = $state()!;
    let ctx: CanvasRenderingContext2D = $state()!;
    const cellSize = 100;

    // --- Dessin de la grille ---
    function drawGrid() {
        for (let y = 0; y < grid.height; y++) {
            for (let x = 0; x < grid.width ; x++) {
                const cell = grid.cells[y][x];
                ctx.fillStyle = "white";
                if ((cell?.agents_on_cell?.length ?? 0) > 0) {
                    ctx.fillStyle = "red";
                }
                ctx.fillRect(x * cellSize, y * cellSize, cellSize, cellSize);
            }
        }
    }

    $effect(() => {
        ctx = canvas.getContext("2d")!;
        drawGrid();
    })
</script>

<canvas
    bind:this={canvas}
    width={grid.width * cellSize}
    height={grid.height * cellSize}
    class="block mx-auto my-0 bg-gray-900"
></canvas>