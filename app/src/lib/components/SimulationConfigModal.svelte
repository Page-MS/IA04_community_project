<script lang="ts">
    import { X } from "lucide-svelte";
    import { fade } from "svelte/transition";
    import { defaultParams, presets, type SimulationParams } from "$types";

    type Props = {
        isOpen: boolean;
        onClose: () => void;
        onSubmit: (params: SimulationParams) => Promise<void>;
    };

    let { isOpen, onClose, onSubmit }: Props = $props();

    let isLoading = $state(false);
    let error = $state<string | null>(null);
    let params = $state<SimulationParams>({ ...defaultParams });

    function applyPreset(name: string) {
        params = { ...presets[name] };
        error = null;
    }

    function validate(): string | null {
        if (params.area_width <= 0 || params.area_height <= 0) return "Grid size must be positive";
        if (params.num_agents <= 0) return "Need at least 1 agent";
        const total = params.worker_proportion + params.teacher_proportion + params.doctor_proportion + params.resident_proportion;
        if (total <= 0) return "At least one profession required";
        return null;
    }

    async function handleSubmit() {
        error = validate();
        if (error) return;

        isLoading = true;
        try {
            await onSubmit(params);
            onClose();
        } catch (e) {
            error = e instanceof Error ? e.message : "Failed to create simulation";
        } finally {
            isLoading = false;
        }
    }
</script>

{#if isOpen}
    <div
        transition:fade={{ duration: 100 }}
        class={["fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50",
            "text-lg text-gray-300"
        ]}
        onclick={onClose}
        onkeydown={(e) => e.key === "Escape" && onClose()}
        role="button"
        tabindex="-1"
    >
        <div
            transition:fade={{ duration: 100 }}
            class={[
                "bg-black/70 rounded-lg shadow-xl border border-gray-700/50 max-w-3xl w-full mx-4 p-6",
                "flex flex-col gap-3"
            ]}
            onclick={(e) => e.stopPropagation()}
            onkeydown={(e) => e.stopPropagation()}
            role="dialog"
            aria-modal="true"
            tabindex="-1"
        >
            <!-- Header -->
            <div class="flex justify-between items-center mb-6">
                <h2 class="text-lg font-bold text-gray-200">New Simulation</h2>
                <button onclick={onClose} class="text-gray-400 hover:text-white cursor-pointer">
                    <X class="w-5 h-5" />
                </button>
            </div>

            <!-- Error -->
            {#if error}
                <div class="bg-red-900/30 border border-red-700 text-red-200 px-3 py-2 rounded mb-4 text-sm">
                    {error}
                </div>
            {/if}

            <!-- Presets -->
            <div class="flex gap-2 mb-6 flex-wrap">
                {#each Object.keys(presets) as name}
                    <button
                        onclick={() => applyPreset(name)}
                        class="px-3 py-1.5 text-xs rounded border border-gray-600/50 text-gray-300 hover:bg-white/10 capitalize"
                    >
                        {name.replace("_", " ")}
                    </button>
                {/each}
            </div>

            <!-- Grid -->
            <div class="grid grid-cols-3 gap-3 mb-4">
                <div>
                    <label for="area_width" class="text-xs text-gray-400">Width</label>
                    <input id="area_width" type="number" bind:value={params.area_width} min="1" max="100"
                        class="w-full px-2 py-1.5 bg-black/40 border border-gray-600/50 rounded text-gray-200 text-sm" />
                </div>
                <div>
                    <label for="area_height" class="text-xs text-gray-400">Height</label>
                    <input id="area_height" type="number" bind:value={params.area_height} min="1" max="100"
                        class="w-full px-2 py-1.5 bg-black/40 border border-gray-600/50 rounded text-gray-200 text-sm" />
                </div>
                <div>
                    <label for="num_agents" class="text-xs text-gray-400">Agents</label>
                    <input id="num_agents" type="number" bind:value={params.num_agents} min="1" max="1000"
                        class="w-full px-2 py-1.5 bg-black/40 border border-gray-600/50 rounded text-gray-200 text-sm" />
                </div>
            </div>

            <!-- Professions -->
            <div class="space-y-2 mb-6">
                {#each [
                    { key: "worker_proportion", label: "Workers" },
                    { key: "teacher_proportion", label: "Teachers" },
                    { key: "doctor_proportion", label: "Doctors" },
                    { key: "resident_proportion", label: "Residents" },
                ] as { key, label }}
                    <div class="flex items-center gap-3">
                        <span class="text-xs text-gray-400 w-16">{label}</span>
                        <input type="range" bind:value={
                            () => {
                                return params[key as keyof SimulationParams] as number
                            },
                            (v: number) => {
                                //@ts-ignore
                                params[key as keyof SimulationParams] = v

                                // Ensure total does not exceed 1
                                const totalOther = Object.keys(params)
                                    .filter(k => k.endsWith("_proportion") && k !== key)
                                    .reduce((sum, k) => sum + (params[k as keyof SimulationParams] as number), 0);
                                if (totalOther + v > 1) {
                                    //@ts-ignore
                                    params[key as keyof SimulationParams] = 1 - totalOther;
                                }
                            }
                        } min="0" max="1" step="0.05"
                            class="flex-1 h-1.5 bg-black/40 rounded appearance-none cursor-pointer"
                        />
                        <span class="text-xs text-gray-500 w-10 text-right">
                            {((params[key as keyof SimulationParams] as number) * 100).toFixed(0)}%
                        </span>
                    </div>
                {/each}
            </div>

            <!-- Trait distribution -->
            <div>Trait distribution (coef between 0 and 10)</div>
            <div class="space-y-2 mb-6 grid grid-cols-3 gap-3">
                {#each [
                    { key: "environmentalist_coefficient", label: "Environmentalist Coefficient" },
                    { key: "parent_coefficient", label: "Parent Coefficient" },
                    { key: "ill_coefficient", label: "Ill Coefficient" },
                    { key: "antisocial_coefficient", label: "Antisocial Coefficient" },
                    { key: "individualiste_coefficient", label: "Individualiste Coefficient" },
                ] as { key, label }}
                    <div class="flex items-center gap-3">
                        <span class="text-xs text-gray-400 w-48">{label}</span>
                        <input type="number" bind:value={params[key as keyof SimulationParams]} min="0" max="10"
                            class="w-16 px-2 py-1.5 bg-black/40 border border-gray-600/50 rounded text-gray-200 text-sm" />
                    </div>
                {/each}
            </div>

            <!-- Seed-->
            <div>
                <label for="seed" class="text-xs text-gray-400">Random Seed (optional)</label>
                <input id="seed" type="number" bind:value={params.seed}
                    class="w-full px-2 py-1.5 bg-black/40 border border-gray-600/50 rounded text-gray-200 text-sm" />
            </div>

            <!-- Actions -->
            <div class="flex justify-end gap-2">
                <button onclick={onClose} class="px-4 py-2 text-gray-400 hover:text-white text-sm">
                    Cancel
                </button>
                <button
                    onclick={handleSubmit}
                    disabled={isLoading}
                    class="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 text-sm disabled:opacity-50 flex items-center gap-2"
                >
                    {#if isLoading}
                        <div class="w-3 h-3 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                    {/if}
                    {isLoading ? "Creating..." : "Create"}
                </button>
            </div>
        </div>
    </div>
{/if}
