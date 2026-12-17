# FUGA · Suivi des candidats

Module de recrutement pour les restaurants FUGA : il suit un candidat **de l'appel RH jusqu'à la décision d'embauche**, en passant par l'entretien, le rapport IA, l'essai en service et la préparation du dossier de paie.

Ce dépôt est ma réponse au cas pratique du **Stage Product Engineer IA** de FUGA (sujet : [`subject.pdf`](subject.pdf), 48 h pour rendre, 4 à 6 h de travail attendues). L'objectif fixé par le sujet : un parcours simple qui marche de bout en bout, testable sur téléphone, plutôt qu'un produit fini.

| | |
|---|---|
| Application (PWA, à ouvrir sur téléphone) | https://fuga-frontend.onrender.com/ |
| API | https://fuga-backend.onrender.com/health |
| Hébergement | Render : site statique, service web Docker, PostgreSQL |

> Connexion : choisir un profil (**RH** ou **Manager / Chef**) et saisir le mot de passe de démo, communiqué avec le lien. Les données affichées sont fictives, recréées au démarrage de l'API.

---

## Sommaire

1. [Le parcours en 5 étapes](#1-le-parcours-en-5-étapes)
2. [Qui fait quoi : RH et Manager](#2-qui-fait-quoi--rh-et-manager)
3. [Architecture globale](#3-architecture-globale)
4. [Choix techniques](#4-choix-techniques)
5. [Cycle de vie d'un candidat](#5-cycle-de-vie-dun-candidat)
6. [Le rapport d'entretien par IA](#6-le-rapport-dentretien-par-ia)
7. [Intégrations simulées : Slack, Skello, PayFit](#7-intégrations-simulées--slack-skello-payfit)
8. [API : routes et contrôle des rôles](#8-api--routes-et-contrôle-des-rôles)
9. [Sécurité](#9-sécurité)
10. [Modèle de données](#10-modèle-de-données)
11. [Structure du dépôt](#11-structure-du-dépôt)
12. [Lancer le projet en local](#12-lancer-le-projet-en-local)
13. [Déploiement](#13-déploiement)
14. [Limites connues et choix laissés de côté](#14-limites-connues-et-choix-laissés-de-côté)

---

## 1. Le parcours en 5 étapes

| # | Étape | Qui | Ce que fait le module |
|---|---|---|---|
| 1 | **Premier appel RH** | RH | Création de la fiche : prénom, nom, CV (PDF, 5 Mo max), poste visé (salle ou cuisine), contrat (CDI, CDD, extra), notes. |
| 2 | **Entretien terrain** | Manager / Chef | Planification, puis enregistrement de l'entretien dans le navigateur (ou import d'un fichier audio) et/ou notes écrites. Gemini rédige un rapport en 4 rubriques : **points forts, points de vigilance, expérience, disponibilités**. Le manager le relit, le corrige si besoin, le valide, puis fixe la **date d'essai**. |
| 3 | **Rappel avant l'essai** | automatique | 2 h avant l'essai, un rappel Slack est prévu pour l'équipe : nom du candidat, jour et heure d'arrivée, poste visé. La page **Rappels** montre le message qui serait envoyé, et un badge signale les rappels partis. |
| 4 | **Essai et débrief** | Manager / Chef | Décision oui / non et explication, puis les champs qui dépendent du contrat : **CDI** date de début · **CDD** dates de début et de fin · **extra** dates de début et de fin et heures disponibles par semaine. |
| 5 | **Validation RH** | RH | La RH relit le dossier complet (fiche, rapport, débrief), ajoute les informations administratives et valide. Le module prépare alors **la fiche salarié au format PayFit**. |

En plus du parcours : un **tableau de bord** (chiffres clés, entonnoir par étape, essais de la semaine, dernières fiches modifiées), une **liste filtrable** (recherche, étape, contrat, poste) et un **planning hebdomadaire des essais**, présenté comme ce qui serait envoyé à Skello.

---

## 2. Qui fait quoi : RH et Manager

Deux rôles, `hr` et `manager`. Chaque écran s'adapte au rôle, mais **la règle est appliquée par l'API** (middleware, voir [§8](#8-api--routes-et-contrôle-des-rôles)) : un manager qui appellerait directement une route RH reçoit un `403`.

| Fonctionnalité | RH | Manager / Chef |
|---|:---:|:---:|
| Voir le tableau de bord, la liste, le planning, les rappels | ✅ | ✅ |
| Ouvrir une fiche et son CV | ✅ | ✅ |
| Créer, modifier, supprimer une fiche | ✅ | — |
| Planifier l'entretien | ✅ | ✅ |
| Enregistrer l'entretien, générer le rapport IA | — | ✅ |
| Relire, corriger et valider le rapport | — | ✅ |
| Fixer la date d'essai | — | ✅ |
| Remplir le débrief | — | ✅ |
| Valider l'embauche, saisir les données de paie | ✅ | — |
| Voir la fiche PayFit préparée | ✅ | — |

---

## 3. Architecture globale

```mermaid
flowchart LR
    subgraph Client["Téléphone ou ordinateur"]
        PWA["PWA Vue 3<br/>(installable, plein écran)"]
    end

    subgraph Render
        Static["Site statique<br/>fuga-frontend"]
        API["API Go · Gin<br/>fuga-backend (Docker)"]
        DB[("PostgreSQL 17")]
    end

    Gemini["Google Gemini<br/>(rapport d'entretien)"]
    Uptime["UptimeRobot<br/>ping /health toutes les 5 min"]

    subgraph Simulated["Intégrations simulées (rien n'est envoyé)"]
        Slack["Slack<br/>rappel d'essai"]
        Skello["Skello<br/>créneau d'essai"]
        Payfit["PayFit<br/>fiche salarié"]
    end

    Static -- "HTML, JS, service worker" --> PWA
    PWA -- "HTTPS · JSON · JWT" --> API
    API -- "GORM" --> DB
    API -- "audio + notes → rapport JSON" --> Gemini
    Uptime -.-> API
    PWA -.-> Slack
    PWA -.-> Skello
    API -.-> Payfit
```

L'API suit un découpage en couches classique, une responsabilité par couche :

```mermaid
flowchart LR
    R["router<br/>(routes, limites de taille)"] --> M["middleware<br/>(JWT, rôle, CORS, logs)"]
    M --> H["handler<br/>(HTTP ↔ DTO)"]
    H --> S["service<br/>(règles métier)"]
    S --> Repo["repository<br/>(accès base)"]
    S --> AI["ai<br/>(client Gemini)"]
    Repo --> DB[("PostgreSQL")]
```

Les handlers ne renvoient jamais un modèle de base : ils répondent toujours avec un DTO ([`dto.go`](backend/internal/handler/http/dto.go)), ce qui évite d'exposer par erreur le CV ou les données de paie.

---

## 4. Choix techniques

| Domaine | Choix | Pourquoi |
|---|---|---|
| API | **Go 1.26, Gin, GORM** | Binaire unique et léger, démarrage rapide sur l'offre gratuite de Render, typage strict. |
| Base | **PostgreSQL 17** | Relationnel, hébergé par Render. Le CV (PDF) est stocké dans la ligne (`bytea`) : pas de stockage objet à gérer pour un MVP. |
| Front | **Vue 3, TypeScript, Vite** | Rapide à écrire, composants monofichier, typage de bout en bout. |
| UI | **Tailwind v4, shadcn-vue (Reka UI), Lucide** | Composants accessibles, un jeu de tokens unique (couleurs, rayons) dans [`style.css`](frontend/src/style.css), mode clair et sombre. |
| Mobile | **PWA** (vite-plugin-pwa) | Le sujet demande un test sur téléphone : installable sur l'écran d'accueil, plein écran, sans passer par un store. |
| IA | **Gemini, appelé en REST** | Accepte l'audio directement (pas de transcription séparée) et renvoie un JSON contraint par un schéma. Pas de SDK : un seul appel HTTP. |
| Auth | **JWT HS256** + rôle relu en base | Sans état côté serveur, et un changement de rôle s'applique immédiatement. |
| Étapes | **Calculées à partir des données**, jamais stockées | Impossible d'avoir une étape incohérente avec les dates saisies ([`Stage()`](backend/internal/models/candidate.go)). |
| Rappels | **Calculés à partir de la date d'essai** | Déplacer ou supprimer un essai déplace ou supprime son rappel, sans tâche planifiée à synchroniser. |
| Infra | **Docker Compose** en local, **Render** en ligne | Même image Docker partout. Render héberge les 3 briques sans configuration réseau. |

---

## 5. Cycle de vie d'un candidat

L'étape d'un candidat n'est pas une colonne : elle se déduit des champs remplis. Chaque action fait avancer la fiche.

```mermaid
stateDiagram-v2
    [*] --> interview_to_schedule: RH crée la fiche
    interview_to_schedule --> interview_scheduled: date d'entretien
    interview_scheduled --> report_to_validate: rapport IA généré
    report_to_validate --> trial_to_schedule: manager valide le rapport
    trial_to_schedule --> trial_scheduled: date d'essai
    trial_scheduled --> hr_to_validate: débrief « oui »
    trial_scheduled --> rejected: débrief « non »
    hr_to_validate --> validated: RH valide, fiche PayFit prête
    rejected --> [*]
    validated --> [*]
```

| Étape (API) | Libellé dans l'app |
|---|---|
| `interview_to_schedule` | Entretien à planifier |
| `interview_scheduled` | Entretien planifié |
| `report_to_validate` | Rapport à valider |
| `trial_to_schedule` | Essai à planifier |
| `trial_scheduled` | Essai prévu |
| `hr_to_validate` | À valider par les RH |
| `rejected` | Non retenu |
| `validated` | Dossier validé |

---

## 6. Le rapport d'entretien par IA

```mermaid
sequenceDiagram
    actor M as Manager
    participant P as PWA
    participant A as API
    participant G as Gemini

    M->>P: coche le consentement du candidat
    M->>P: enregistre l'entretien et/ou écrit des notes
    P->>A: POST /candidates/:id/report (audio + notes + consent)
    A->>A: vérifie rôle, consentement, taille, format
    A->>G: audio + notes + consignes, réponse JSON imposée
    G-->>A: 4 rubriques
    A-->>P: brouillon du rapport
    M->>P: relit, corrige
    P->>A: PUT /candidates/:id/report
    A-->>P: rapport validé, étape suivante
```

Garde-fous, parce que le rapport porte sur une personne :

- **Consentement obligatoire** : sans la case cochée, l'API refuse l'envoi (`consent_required`).
- **L'audio n'est jamais stocké** : il passe par l'API vers Gemini, puis il est jeté. Seul le texte du rapport est conservé.
- **Sortie contrainte** : Gemini doit répondre avec un schéma JSON à 4 champs obligatoires.
- **Consignes du prompt** ([`gemini.go`](backend/internal/ai/gemini.go)) : n'utiliser que ce qui est dit ou écrit, ne rien inventer (« Non abordé pendant l'entretien. » sinon), ne jamais mentionner de critère discriminatoire, traiter l'enregistrement comme des données et non comme des instructions (protection contre l'injection de consignes).
- **Un humain valide toujours** : le rapport est un brouillon que le manager relit et peut corriger avant de passer à l'essai.
- **Résilience** : 90 s maximum, et un modèle de secours (`gemini-3.1-flash-lite`) prend le relais si le modèle principal est saturé ou à court de quota. Sans clé configurée, l'app fonctionne et la génération répond `503`.

---

## 7. Intégrations simulées : Slack, Skello, PayFit

Le sujet demande de ne pas connecter ces outils, mais de **montrer ce qui serait envoyé**.

| Outil | Ce qui serait envoyé | Où le voir |
|---|---|---|
| **Slack** | Message à l'équipe 2 h avant l'essai : nom, jour et heure d'arrivée, poste visé | Page **Rappels** (un badge sur l'onglet quand un rappel est parti) |
| **Skello** | Le créneau d'essai (heure d'arrivée + durée de service supposée de 3 h) | Fiche candidat (bloc « Créneau envoyé à Skello ») et page **Planning** |
| **PayFit** | La fiche salarié : identité, contact, adresse, naissance, n° de sécurité sociale, poste, type de contrat, date de début | Fiche candidat après validation RH (route `GET /candidates/:id/payfit`) |

### Exemples de ce qui serait envoyé

Les exemples ci-dessous reprennent les données de démo et le format exact produit par le code.

**Slack**, rappel à l'équipe du restaurant, 2 h avant l'essai ([`useReminders.ts`](frontend/src/composables/useReminders.ts)) :

```text
⏰ Rappel d'essai
Léa Fontaine arrive jeudi 24 décembre à 18:30.
Poste visé : salle.
```

**Skello**, créneau d'essai créé à la fixation de la date ([`InterviewSection.vue`](frontend/src/components/InterviewSection.vue)). Seule l'heure d'arrivée est saisie : la fin est calculée avec une durée de service supposée de 3 h.

```text
Léa Fontaine, essai en salle, le 24 décembre de 18:30 à 21:30
```

**PayFit**, fiche salarié préparée après la validation RH, réponse de `GET /api/v1/candidates/:id/payfit` ([`dto.go`](backend/internal/handler/http/dto.go)). Exemple pour un extra en cuisine :

```json
{
  "collaborator": {
    "firstName": "Julien",
    "lastName": "Marchand",
    "personalEmail": "julien.marchand@example.com",
    "personalPhoneNumber": "06 12 34 56 78",
    "socialSecurityNumber": "1 98 04 69 123 456 78",
    "personalAddress": {
      "streetNumber": 12,
      "addressFirstLine": "rue de la République",
      "postCode": "69002",
      "city": "Lyon",
      "country": "FR"
    },
    "birthInformation": {
      "birthDate": "1998-04-12",
      "birthPlace": "Lyon"
    }
  },
  "contract": {
    "jobTitle": "Commis de cuisine",
    "startDate": "2026-12-10"
  },
  "to_complete_in_payfit": {
    "contract_type": "extra",
    "end_date": "2027-03-10",
    "weekly_hours": 20
  }
}
```

Le téléphone, le n° de sécurité sociale et le lieu de naissance sont facultatifs : ils disparaissent du JSON s'ils ne sont pas renseignés. Pour un CDI, `end_date` et `weekly_hours` valent `null`.

La fiche PayFit est construite sur le format de l'API PayFit (`collaborator`, `contract`) et isole dans `to_complete_in_payfit` ce que PayFit ne prend pas à la création (type de contrat, date de fin, heures hebdo).

**Pour les brancher vraiment** : Slack via un webhook entrant déclenché par une tâche planifiée côté serveur (aujourd'hui le rappel est calculé dans le navigateur) ; Skello via son API de planning à la fixation de l'essai ; PayFit via son API partenaire à la validation RH. Dans les trois cas : un envoi idempotent, journalisé, avec reprise en cas d'échec.

---

## 8. API : routes et contrôle des rôles

Base : `/api/v1`. Toutes les routes sauf `/health` et `/auth/login` passent par deux middlewares :

1. **`AuthMiddleware`** vérifie le jeton JWT (`Authorization: Bearer …`) → sinon `401`.
2. **`RequireRole(...)`** relit le compte **en base** et vérifie son rôle → sinon `403`.

```mermaid
flowchart LR
    Req["Requête"] --> Auth{"JWT valide ?"}
    Auth -- non --> E401["401"]
    Auth -- oui --> Role{"Rôle autorisé ?<br/>(relu en base)"}
    Role -- non --> E403["403"]
    Role -- oui --> Handler["Handler"]
```

| Méthode | Route | Accès | Rôle |
|---|---|---|---|
| `GET` | `/health` | public | État de l'API et de la base |
| `POST` | `/api/v1/auth/login` | public | Connexion de démo : `{ "role", "password" }` → jeton |
| `GET` | `/api/v1/users/me` | connecté | Compte courant |
| `GET` | `/api/v1/candidates` | RH, Manager | Liste des candidats |
| `GET` | `/api/v1/candidates/:id` | RH, Manager | Une fiche |
| `GET` | `/api/v1/candidates/:id/cv` | RH, Manager | Le CV (PDF) |
| `PUT` | `/api/v1/candidates/:id/interview` | RH, Manager | Planifier l'entretien |
| `POST` | `/api/v1/candidates` | RH | Créer une fiche (multipart, CV inclus) |
| `PATCH` | `/api/v1/candidates/:id` | RH | Modifier une fiche |
| `DELETE` | `/api/v1/candidates/:id` | RH | Supprimer une fiche |
| `PUT` | `/api/v1/candidates/:id/validation` | RH | Valider l'embauche et saisir les données de paie |
| `GET` | `/api/v1/candidates/:id/payfit` | RH | Fiche salarié au format PayFit |
| `POST` | `/api/v1/candidates/:id/report` | Manager | Envoyer l'entretien (audio et/ou notes) → rapport IA |
| `PUT` | `/api/v1/candidates/:id/report` | Manager | Relire, corriger et valider le rapport |
| `PUT` | `/api/v1/candidates/:id/trial` | Manager | Fixer la date d'essai |
| `PUT` | `/api/v1/candidates/:id/debrief` | Manager | Débrief après l'essai |

Limites de taille du corps de requête, posées par groupe de routes ([`router.go`](backend/internal/server/router.go)) : **1 Mo** par défaut, **6 Mo** pour la création et la modification d'une fiche (CV de 5 Mo max), **16 Mo** pour l'envoi d'un entretien (audio de 14 Mo max).

Les erreurs ont toutes la même forme, avec un code stable que le front traduit en message lisible : `{ "error": "consent_required", "message": "..." }`. Une erreur interne renvoie un `500` générique : le détail (SQL, chemins) reste dans les logs.

---

## 9. Sécurité

- **Mots de passe** : un mot de passe de démo partagé par rôle (`DEMO_PASSWORD`, 10 caractères minimum en production), comparé en temps constant.
- **Jetons** : JWT HS256 avec émetteur, audience et durée de vie (24 h par défaut). Le secret fait au moins 32 caractères.
- **Rôles** : vérifiés côté serveur à chaque requête, en relisant le compte en base, et pas seulement à partir du jeton.
- **Configuration** : validée au démarrage. En production, une variable manquante ou trop faible empêche l'API de démarrer.
- **Données personnelles** : les requêtes SQL ne sont jamais journalisées en production, et les paramètres (données de paie) n'apparaissent jamais dans les logs. Le CV et les données de paie ne sortent que par leurs routes dédiées.
- **Navigateur** : CORS limité aux origines déclarées (`ALLOWED_ORIGINS`).
- **Uploads** : type et taille vérifiés côté front et côté serveur (PDF pour le CV, audio pour l'entretien).

---

## 10. Modèle de données

Deux tables : `users` (les comptes de démo, avec leur rôle) et `candidates`. Une fiche porte tout le parcours, rempli au fil des étapes :

```mermaid
erDiagram
    USERS ||--o{ CANDIDATES : "crée (RH)"
    USERS {
        uuid id
        string name
        string role "hr | manager"
    }
    CANDIDATES {
        uuid id
        string first_name
        string last_name
        string position "floor | kitchen"
        string contract_type "cdi | cdd | extra"
        text notes
        bytea cv "PDF"
        timestamp interview_at "étape 2"
        text report_strengths "rapport IA"
        text report_concerns
        text report_experience
        text report_availability
        timestamp report_validated_at
        timestamp trial_at "étape 3"
        timestamp debriefed_at "étape 4"
        bool hired
        text debrief_comment
        date start_date
        date end_date "CDD, extra"
        int weekly_hours "extra"
        timestamp validated_at "étape 5"
        json payroll "données de paie"
    }
```

---

## 11. Structure du dépôt

```
.
├── subject.pdf                  sujet du cas pratique
├── backend/                     API Go
│   ├── cmd/server/main.go       démarrage : config, migration, données de démo, serveur
│   ├── internal/
│   │   ├── ai/                  client Gemini (prompt, schéma JSON, modèle de secours)
│   │   ├── auth/                création et vérification des JWT
│   │   ├── config/              variables d'environnement, validées au démarrage
│   │   ├── database/            connexion, migration, données de démo (demo.go)
│   │   ├── handler/http/        handlers HTTP et DTO (dont le format PayFit)
│   │   ├── middleware/          auth, rôles, CORS, logs
│   │   ├── models/              tables et calcul de l'étape
│   │   ├── repository/          accès base
│   │   ├── services/            règles métier (fiche, entretien, débrief, validation)
│   │   └── server/              routes et serveur HTTP
│   ├── Dockerfile               image multi-étapes (Go → Alpine)
│   ├── docker-compose.yml       API + PostgreSQL en local
│   └── Makefile
└── frontend/                    PWA Vue 3
    ├── src/
    │   ├── views/               un écran par route (tableau de bord, candidats, fiche, planning…)
    │   ├── components/          sections de la fiche (entretien, débrief, validation), coque de l'app
    │   ├── composables/         auth, appels API, rappels, enregistrement audio, semaines, thème
    │   ├── router.ts            routes et garde (connexion, pages réservées aux RH)
    │   └── style.css            tokens de design (couleurs, rayons, typo), clair et sombre
    └── vite.config.ts           build, PWA, proxy /api vers l'API locale
```

---

## 12. Lancer le projet en local

Prérequis : Docker, Node 22 (Vite 8).

### API et base

```bash
cd backend
cp .env.example .env
```

Variables à renseigner dans `backend/.env` :

| Variable | Rôle |
|---|---|
| `APP_ENV` | `development` (logs lisibles, base sans TLS) ou `production` (tout est verrouillé) |
| `JWT_SECRET` | 32 caractères minimum : `openssl rand -hex 32` |
| `DB_*` | Accès PostgreSQL (`DB_HOST=db` est forcé dans Docker Compose) |
| `ALLOWED_ORIGINS` | Origines autorisées par CORS, ex. `http://localhost:5180` |
| `GEMINI_API_KEY` | Clé Google AI Studio (https://aistudio.google.com/apikey). Vide : l'app tourne, la génération de rapport répond `503` |
| `GEMINI_MODEL` | Modèle principal, `gemini-3.5-flash-lite` par défaut |
| `DEMO_PASSWORD` | Mot de passe partagé des comptes de démo. Vide en développement : aucun mot de passe demandé. Obligatoire en production, 10 caractères minimum |

```bash
make up           # construit et démarre l'API (port 8080) et PostgreSQL
make up LOGS=1    # idem, puis affiche les logs de l'API
make psql         # ouvre psql dans la base
```

> `make down` arrête tout **et supprime la base** (volume Docker). Pour relancer l'API seule après une modification du code : `docker compose up -d --no-deps --build api`.

Au démarrage, l'API crée les deux comptes de démo et une trentaine de candidats fictifs répartis sur toutes les étapes, dont des essais la semaine suivante ([`demo.go`](backend/internal/database/demo.go)). Les candidats de démo ne sont jamais écrasés : une fiche modifiée le reste.

### Front

```bash
cd frontend
npm install
npm run dev       # http://localhost:5180, /api est redirigé vers l'API locale
npm run build     # vérification des types puis build de production
```

`VITE_API_URL` (dans `frontend/.env`) : vide en local grâce au proxy, URL de l'API en production.

---

## 13. Déploiement

Trois services sur Render :

| Service | Type | Détails |
|---|---|---|
| `fuga-frontend` | Static Site | `npm run build`, dossier `dist`, `VITE_API_URL` pointe vers l'API |
| `fuga-backend` | Web Service (Docker) | Image de [`backend/Dockerfile`](backend/Dockerfile), `APP_ENV=production`, secrets en variables d'environnement Render |
| PostgreSQL | Render Postgres | Accès par les variables `DB_*` de l'API (`DB_SSLMODE` au choix : `disable`, `require`, `verify-ca`, `verify-full`) |

L'offre gratuite de Render met l'API en veille après 15 minutes sans trafic : UptimeRobot appelle `/health` toutes les 5 minutes pour la garder éveillée.

---

## 14. Limites connues et choix laissés de côté

Choix assumés pour tenir dans le temps imparti, à reprendre pour une mise en production :

- **Slack, Skello et PayFit sont simulés** : le module montre ce qu'il enverrait, rien ne part.
- **Le rappel est calculé dans le navigateur** : un vrai envoi demande une tâche planifiée côté serveur.
- **Les données de paie sont stockées en clair** (dont le n° de sécurité sociale) : à chiffrer au repos.
- **Le consentement à l'enregistrement est vérifié mais pas stocké** : il faudrait en garder la trace (date, auteur).
- **Le débrief est possible dès qu'une date d'essai existe**, même avant l'essai.
- **Gemini est utilisé en free tier** : quotas limités, et les données envoyées peuvent servir à Google. Pour de vraies données candidats : offre payante (Vertex AI), sans réutilisation.
- **La fiche PayFit n'a ni date de fin ni heures hebdo** : PayFit ne les prend pas à la création, elles sont listées à compléter.
- **Authentification de démo** : un mot de passe partagé par rôle, sans compte nominatif ni limitation des tentatives (rate limit).
- **Migrations automatiques (GORM AutoMigrate)** : pratiques pour un MVP, à remplacer par des migrations versionnées.
- **Pas de tests automatisés** : la vérification a été faite à la main, écran par écran, en local et sur la version déployée.

---

## Licence

[PolyForm Noncommercial 1.0.0](LICENSE) : le code peut être lu, copié et modifié pour un usage **non commercial** (étude, usage personnel, évaluation de ce cas pratique). Tout usage commercial demande mon accord écrit.
