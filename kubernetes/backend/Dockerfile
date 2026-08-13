# Utilisation de l'image de base Golang
FROM golang:1.22-alpine

# Installation de git
# RUN apk add --no-cache git

# Répertoire de travail
WORKDIR /app

# Copier les fichiers Go dans le conteneur
COPY kubernetes/backend /app

# Initialiser le module Go pour le package websocket
WORKDIR /app/websocket
RUN go mod init websocket

# Initialiser le module Go pour le package controllers
WORKDIR /app/controllers
RUN go mod init controllers

# Initialiser le module Go pour le package repositories
WORKDIR /app/repositories
RUN go mod init repositories

# Copier le dossier database dans le conteneur
COPY kubernetes/consumers/database /app/database

# Initialiser le module Go pour le package database
WORKDIR /app/database
RUN go mod init database

# Revenir au répertoire de travail principal
WORKDIR /app

# Initialiser le module Go
RUN go mod init backend

# Spécifier la version d'un module
RUN go mod edit -require=github.com/ugorji/go/codec@v1.2.12

# Utiliser les modules locaux
RUN go mod edit -replace=github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database=./database
RUN go mod edit -replace=github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/backend/websocket=./websocket
RUN go mod edit -replace=github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/backend/controllers=./controllers
RUN go mod edit -replace=github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/backend/repositories=./repositories

# Installer les dépendances et compiler l'application
RUN go mod tidy
RUN go build -o backend .

# Commande pour exécuter l'application
CMD ["./backend"]