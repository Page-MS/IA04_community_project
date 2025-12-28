/**
 * Svelte 5 runes-based modal state management
 */

class SimulationModalState {
    isOpen = $state(false);

    open() {
        this.isOpen = true;
    }

    close() {
        this.isOpen = false;
    }

    toggle() {
        this.isOpen = !this.isOpen;
    }
}

export const simulationModal = new SimulationModalState();
