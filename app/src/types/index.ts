interface Position {
    x: number;
    y: number;
}
export interface Agent {
    id: string;
    name: string;
    traits: string[];
    mood: string;
    profession: string;
    agents_croises?: string[];
    home?: Building;
    work?: Building;
    annoyance_level?: number;
}
export interface Building {
    Type: string;
}
interface Grid {
    width: number;
    height: number;
    cells: Cell[][];
    agent_positions: Record<Agent['id'], Position>;
    building_positions: Record<Building['Type'], Position>;
}
export interface Cell {
    x: number;
    y: number;
    agents_on_cell?: Agent[]
    building?: Building
}

export interface DayTimeClock {
    day: string;
    phase: string;
    hour: number;
}

export interface Env {
    agents: Agent[],
    buildings: Building[],
    grid: Grid,
    day_time_clock: DayTimeClock
}

export type Simu = {
    env: Env;
    state: "running" | "paused" | "stopped";
    proposition_counter: number;
    step: number;
    similarity: number;
}