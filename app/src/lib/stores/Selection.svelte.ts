import type { Agent, Cell} from '$types';
class AgentSelectionStore {
    selected: Agent | null = $state(null);

    select(item: Agent) {
        this.selected = item;
    }

    clear() {
        this.selected = null;
    }
}

class CellSelectionStore {
    selected: Cell | null = $state(null);

    select(cell: Cell) {
        this.selected = cell;
    }

    clear() {
        this.selected = null;
    }
}

class SelectionStore {
    agentStore: AgentSelectionStore;
    cellStore: CellSelectionStore;
    selected: boolean = $state(false);

    constructor() {
        this.agentStore = new AgentSelectionStore();
        this.cellStore = new CellSelectionStore();
    }

    getSelectedAgent(): Agent | null {
        return this.agentStore.selected;
    }

    getSelectedCell(): Cell | null {
        return this.cellStore.selected;
    }

    selectAgent(agent: Agent) {
        this.cellStore.clear();
        this.agentStore.select(agent);
        this.selected = true;
    }

    selectCell(cell: Cell) {
        this.agentStore.clear();
        this.cellStore.select(cell);
        this.selected = true;
    }

    clear() {
        this.agentStore.clear();
        this.cellStore.clear();
        this.selected = false;
    }
}

export const selectionStore = new SelectionStore();