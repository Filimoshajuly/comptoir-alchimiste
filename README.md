# ⚗️ Le Comptoir de l'Alchimiste

Des aventuriers commandent des potions. Chaque potion est brassée dans un chaudron capricieux : parfois lent, parfois explosif.
Le Comptoir est déjà écrit et **déjà instrumenté avec OpenTelemetry**. Il ne lui manque que tout le reste : des images, un environnement local et un déploiement observable.

## L'application

```
 navigateur ──► vitrine ──► comptoir ──► chaudron
               (Node.js)   (Python)      (Go)
                              │
                              ▼
                           postgres
```

| Service | Langage | Port | Rôle | Variables attendues |
|---|---|---|---|---|
| `vitrine` | Node.js 26 | 3000 | Page web, et client automatique qui passe une commande toutes les 2 s | `COMPTOIR_URL`, `CLIENT_AUTO` (`true` ou `false`) |
| `comptoir` | Python 3.14 | 8000 | Prend les commandes et les enregistre dans Postgres | `CHAUDRON_URL`, `PGHOST`, `PGUSER`, `PGPASSWORD`, `PGDATABASE` |
| `chaudron` | Go 1.27 | 8080 | Brasse les potions, explose parfois (erreur 500) | aucune |
| `postgres` | Postgres 18 | 5432 | Le grimoire des commandes | |

Les trois services exposent `GET /sante` (le processus répond). `comptoir` expose aussi `GET /pret` (la base répond).
Chaque service a ses tests : `go test ./...`, `pytest`, `npm test`.

**Télémétrie.** Chaque service envoie traces, métriques et logs en OTLP/HTTP dès qu'il reçoit ces deux variables :

- `OTEL_EXPORTER_OTLP_ENDPOINT` : l'adresse du collecteur, port 4318 ;
- `OTEL_SERVICE_NAME` : le nom du service tel qu'il apparaîtra dans Grafana.

Sans ces variables, `vitrine` et `chaudron` n'envoient rien. `comptoir`, lui, essaie quand même `localhost:4318` et remplit ses logs d'erreurs : en local, désactivez sa télémétrie avec `OTEL_SDK_DISABLED=true`.

Pour l'exécution :

- `vitrine` se lance avec `node --require ./telemetrie.js serveur.js` ;
- `comptoir` se lance avec `opentelemetry-instrument waitress-serve --port=8000 comptoir:app`, et a besoin de `OTEL_LOGS_EXPORTER=otlp` pour envoyer ses logs ;
- `chaudron` est un binaire Go autonome.

## Objectif

Livrer le Comptoir de bout en bout : des images, un environnement local qui démarre en une commande, un déploiement sur Kubernetes, et la preuve, **observée** dans Grafana, que tout fonctionne.

Ce projet blanc n'est pas noté : c'est une répétition. Vous travaillez en binôme ou en trinôme, et l'IA est autorisée. Relisez tout ce qu'elle produit : en observabilité, une variable obsolète fait disparaître des données **sans aucune erreur**.

## Étapes

1. Lire le code des trois services (10 minutes, pas plus)
2. Écrire un Dockerfile par service
3. Démarrer toute l'application avec Docker Compose
4. Créer un profil minikube `comptoir`
5. Charger les trois images dans minikube (commandes ci-dessous)
6. Installer la stack de monitoring LGTM (commandes ci-dessous)
7. Écrire les manifests Kubernetes et déployer dans le namespace `comptoir`
8. Brancher les trois services sur la stack LGTM
9. Observer : une trace, des logs, des métriques

⚠️ Une exigence nouvelle sera annoncée en cours de route.

## Charger les images dans minikube (étape 5)

Pas de registre : on construit les images sur sa machine, puis on les copie dans le cluster.

Nommez vos images `comptoir-alchimiste/<service>:1.0`. Dans Compose, ajoutez une clé `image:` à côté de `build:`, pour que `docker compose build` leur donne ce nom.

```bash
docker compose build
minikube -p comptoir image load comptoir-alchimiste/vitrine:1.0
minikube -p comptoir image load comptoir-alchimiste/comptoir:1.0
minikube -p comptoir image load comptoir-alchimiste/chaudron:1.0
minikube -p comptoir image ls          # doit lister les trois images comptoir-alchimiste/…
```

Dans les manifests, utilisez ces noms exacts, avec `imagePullPolicy: Never` : Kubernetes doit prendre l'image déjà chargée, et ne surtout pas aller la chercher sur Docker Hub. Évitez le tag `latest`, pour lequel Kubernetes tente toujours un téléchargement par défaut.

Après chaque modification d'un service : reconstruire, recharger l'image, puis `kubectl -n comptoir rollout restart deployment/<service>`.

## Installer la stack LGTM (étape 6)

Ces commandes sont fournies : Helm n'est pas l'objet du TP. Lancez-les depuis le dossier `observabilite/` de votre dépôt, qui contient les fichiers de valeurs.

```bash
cd observabilite
kubectl config current-context        # doit afficher : comptoir
```

Ajouter les catalogues de charts :

```bash
helm repo add grafana-community https://grafana-community.github.io/helm-charts
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
helm repo update
```

Créer le namespace, puis installer les cinq briques :

```bash
kubectl create namespace observabilite
helm install loki grafana-community/loki --version 22.1.1 -f loki.yaml -n observabilite
helm install tempo grafana-community/tempo --version 3.2.2 -f tempo.yaml -n observabilite
helm install prometheus prometheus-community/prometheus --version 31.3.0 -f prometheus.yaml -n observabilite
helm install collecteur open-telemetry/opentelemetry-collector --version 0.185.0 -f collecteur.yaml -n observabilite
helm install grafana grafana-community/grafana --version 15.1.0 -f grafana.yaml -n observabilite
```

Attendre que les 5 pods soient prêts (3 à 5 minutes la première fois) :

```bash
kubectl -n observabilite get pods -w
```

Ouvrir Grafana (utilisateur `admin`). Dans un terminal, afficher le mot de passe :

```bash
kubectl -n observabilite get secret grafana -o go-template='{{index .data "admin-password" | base64decode}}'
```

Dans un autre terminal, à laisser ouvert :

```bash
kubectl -n observabilite port-forward svc/grafana 3000:80
```

Grafana répond alors sur http://localhost:3000. Les sources Prometheus, Loki et Tempo sont déjà déclarées : menu **Explore**.

Pour brancher un service, l'adresse du collecteur dans le cluster est `http://collecteur.observabilite:4318`.

## C'est fini quand

- [ ] Les trois images sont construites et disponibles dans minikube.
- [ ] Une seule commande démarre l'application en local.
- [ ] Les quatre composants tournent dans le namespace `comptoir`, sans redémarrage en boucle.
- [ ] Dans Grafana, on voit **une trace qui traverse vitrine, comptoir et chaudron** (Tempo), les logs des trois services (Loki) et la métrique `chaudron_potions_brassees_total` (Prometheus).

## Extensions

- Scanner les images avec Trivy, et décider quoi faire des failles.
- Écrire un workflow GitHub Actions qui lance les tests des trois services à chaque push.
- Le compléter : publier les images sur GHCR après fusion sur `main` seulement, taguées par SHA, puis déployer ces images-là à la place des images locales.
- Tenir un fichier `DECISIONS.md` : ce que vous avez observé, preuves à l'appui (identifiants de trace, sorties de commandes, captures).
- Un crash-test : supprimer le pod Postgres. Qu'est-ce qui survit ? Qu'est-ce qui reste coincé ?
- Un crash-test sur le `chaudron` : que voit-on dans les traces pendant qu'un pod disparaît ?
- Un tableau de bord Grafana « Santé du Comptoir » : commandes par minute, taux d'explosion, latence par service.
- Une règle d'alerte quand le taux d'explosion dépasse 10 %.
