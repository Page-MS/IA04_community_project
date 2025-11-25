interface Position {
    x: number;
    y: number;
}
export interface Agent {
    id: string;
    name: string;
    traits: string[];
    mood: string;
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
export type Simu = {
    agents: Agent[],
    buildings: Building[],
    grid: Grid
}