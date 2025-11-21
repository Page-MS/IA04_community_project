interface Position {
    x: number;
    y: number;
}
export interface Agent {
    Id: string;
    Name: string;
    Traits: string[];
    Mood: string;
}
interface Building {
    Type: string;
}
interface Grid {
    width: number;
    height: number;
    cells: Cell[][];
    agent_positions: Record<Agent['Id'], Position>;
}
interface Cell {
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