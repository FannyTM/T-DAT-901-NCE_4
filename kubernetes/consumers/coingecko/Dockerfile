# Utilisation de l'image de base Golang
FROM golang:1.22-alpine

# Répertoire de travail
WORKDIR /app

# Copier les fichiers Go dans le conteneur
COPY kubernetes/consumers/coingecko /app

# Copier le dossier database dans le conteneur
COPY kubernetes/consumers/database /app/database

# Initialiser le module Go pour le package database
WORKDIR /app/database
RUN go mod init database

# Revenir au répertoire de travail principal
WORKDIR /app

# Initialiser le module Go
RUN go mod init coingecko-consumer

# Utiliser un module local
RUN go mod edit -replace=github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database=./database

# Installer les dépendances et compiler l'application
RUN go mod tidy
RUN go build -o coingecko-consumer .

# Commande pour exécuter l'application
CMD ["./coingecko-consumer"]
