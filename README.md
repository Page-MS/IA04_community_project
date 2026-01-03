# IA04 Community Project

Simulation multi-agents dans un environnement avec bâtiments, professions et traits de personnalité. Chaque agent a une maison, un travail et des comportements influencés par ses traits.  

![image](https://github.com/user-attachments/assets/539e0932-9d4b-4dd1-bc37-e2ad8cffedb6)

---

## Prérequis

- Go ≥ 1.20  
- Node.js ≥ 24  
- pnpm is preferred over npm (`npm install -g pnpm`)

---

## Lancer la simulation

Il faut ouvrir **2 terminaux** :  

1. **Backend / Simulation** 
```bash
go run cmd/main.go
```
1. **Frontend / Web App** 
```bash
cd app/
pnpm install # or yarn/pnpm install
pnpm run dev # or yarn dev / pnpm dev
```

---

## Config rapide

- Les paramètres principaux (taille de la grille, nombre d’agents, proportions de professions, traits) sont dans `pkg/builder/params.go`.  
- Les bâtiments (maisons, écoles, hôpitaux, usines) sont générés automatiquement si non spécifiés.  
- La distribution des agents et leurs traits peut être modifiée pour tester différents scénarios.

## Structure du projet

```bash
IA04_community_project/
├─ cmd/main.go # point d’entrée simulation
├─ pkg/common/ # définitions d’agents, bâtiments, traits
├─ pkg/simulation/ # logique simulation
├─ pkg/builder/ # configuration et génération simulation
└─ app/ # interface web pour visualiser la simulation
```