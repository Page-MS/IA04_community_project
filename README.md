# Simulation des conséquences de la décision par consentement dans des communautés.

Cette simulation multi-agents vise à saisir les conséquences qu'auraient la mise en place d'un système de décision par consentement automatisé dans des communauté de différentes dimensions et caractéristiques. 


<img width="1841" height="948" alt="Capture d’écran du 2026-01-04 14-07-33" src="https://github.com/user-attachments/assets/a814283b-ae68-4c1b-9815-fe6f4c109f86" />


Les agents interagissent dans un environnement de taille variables avec différents bâtiments, professions et traits de personnalité. Chaque agent a une maison, un travail et des comportements influencés par ses traits.

Les agents font périodiquement des propositions influençant la vie de la communauté (par exemple, la construction d'une école). Leur processus de décision suit ensuite le procédé de décision par consentement automatisé. 

Les agents peuvent ainsi faire des objections. Ces dernières adviennent en fonction des traits de l'agent (par exemple une attention à l'environnement), de la proximité de son domicile et de son travail à la dite proposition mais aussi de l'avis des agents qu'iel croise au sein de la simulation.

---

## Prérequis

- Go ≥ 1.20  
- Node.js ≥ 24  
- pnpm est préféré plutôt que npm (`npm install -g pnpm`)

---

## Lancer la simulation

Il faut ouvrir **2 terminaux**

### Frontend / Web App

```bash
cd app/
pnpm install # or npm install
pnpm run dev # or npm run dev
```

Ouvrir son navigateur à [http://localhost:5173]

### Backend / Simulation

```bash
go run cmd/main.go
```

Ou voir la version Print dans le terminal

### Ou sinon, Docker :)

A la racine du projet

```bash
docker compose up
```

Ouvrir son navigateur à [http://localhost:3000]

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

# Conclusions 

* La décision par consentement semble à grande échelle favoriser l’entre-soi (milieux sociaux, valeurs, etc). Ceci est observé par une similarité croissante des agents et la disparition de professions.
* Avoir une disproportion d’un groupe amène soit à pousser tout les autres à quitter la simulation soit à un effet “de bulle” auto-entretenant leur négativité les amenant eux à partir
* Le système d’objections ne permet pas nécessairement de démocratie plus “directe” sans des instances de discussions, de médiation et de partage de savoirs

Ainsi, la mise en place d'un système informatique de décision par consentement pour des communauté de plusieurs centaines d’individus semble présenter des propriétés néfastes. Pour rendre ce système viable, il devrait être accompagné d'instances de discussions, médiation et de partage de connaissance pour accompagner le processus de décision.
