interface Agent {
    Id: string;
    Name: string;
    Traits: string[];
    Mood: string;
}
interface Building {
    type: string;
}
interface Grid {
    width: number;
    height: number;
    cells: Cell[][]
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