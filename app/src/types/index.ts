import type { SvelteMap } from "svelte/reactivity";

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
    Id: number;
    Type: string;
    Position: Position;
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

export type Proposition = {
    id: number;
    building_type: Building;
    coords: Position;
    kind: number;
}

export type Objection = {
    id: string;
    proposition_initiale: Proposition;
    proposition_nouvelle: Proposition;
    agent_id: string;
}

export type PropositionTurn = {
    proposition: Proposition;
    objections: Objection[];
}

export type Simu = {
    env: Env;
    state: "running" | "paused" | "stopped";
    proposition_counter: number;
    propositions: PropositionTurn[];
    step: number;
    similarity: number;
}

export type Differences = {
    createdBuildings?: Building[];
    destroyedBuildings?: Building[];
    newAgents?: Agent[];
    leavingAgents?: Agent[];
}
export type DifferenceMap = SvelteMap<number, Differences>;

// Simulation configuration
export type SimulationParams = {
    area_width: number;
    area_height: number;
    num_agents: number;

    worker_proportion: number;
    teacher_proportion: number;
    doctor_proportion: number;
    resident_proportion: number;

    environmentalist_coefficient?: number;
    parent_coefficient?: number;
    ill_coefficient?: number;
    antisocial_coefficient?: number;
    individualiste_coefficient?: number;

    seed?: string;
}

export const defaultParams: SimulationParams = {
    area_width: 15,
    area_height: 15,
    num_agents: 200,
    worker_proportion: 0.25,
    teacher_proportion: 0.25,
    doctor_proportion: 0.25,
    resident_proportion: 0.25,
    environmentalist_coefficient: 3,
    parent_coefficient: 3,
    ill_coefficient: 2,
    antisocial_coefficient: 1,
    individualiste_coefficient: 2,
};

export const presets: Record<string, SimulationParams> = {
    default: defaultParams,
    quick_test: { 
        area_width: 8, 
        area_height: 8, 
        num_agents: 20, 
        worker_proportion: 0.5, 
        teacher_proportion: 0.25, 
        doctor_proportion: 0.15, 
        resident_proportion: 0.1,
    },
    balanced: { 
        area_width: 20, 
        area_height: 20, 
        num_agents: 300, 
        worker_proportion: 0.25, 
        teacher_proportion: 0.25, 
        doctor_proportion: 0.25, 
        resident_proportion: 0.25, 
    },
    large: { 
        area_width: 30, 
        area_height: 30, 
        num_agents: 500, 
        worker_proportion: 0.35, 
        teacher_proportion: 0.25, 
        doctor_proportion: 0.2, 
        resident_proportion: 0.2, 
    },
};