# Cells

Cells are the base of the grid system. They express what content is contained within a grid layout.

-> If a building is on the cells, the building will be displayed on top of the cells.
-> Many cells can point to the same building, allowing buildings to span multiple cells.

## Cell life cycle

Cells are created when a grid is created. They are destroyed when the grid is destroyed.

We can not recreate cells but only modify existing cells (building or agents).
