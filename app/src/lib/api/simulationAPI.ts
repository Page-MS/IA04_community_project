import type { SimulationParams } from "$types";

const API_BASE = "http://localhost:8080";

export async function createSimulation(params: SimulationParams): Promise<void> {
    const res = await fetch(`${API_BASE}/api/simulations/create`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(params),
    });

    if (!res.ok) {
        const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
        throw new Error(err.error || "Failed to create simulation");
    }
}
