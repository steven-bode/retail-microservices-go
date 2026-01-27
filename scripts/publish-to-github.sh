#!/bin/bash
# Script zum Veröffentlichen des Repositories auf GitHub

set -e

REPO_NAME="retail-microservices-go"
GITHUB_USER=$(git config user.name 2>/dev/null || echo "YOUR_GITHUB_USERNAME")

echo "=== GitHub Repository Setup ==="
echo ""
echo "1. Erstelle lokales Git Repository..."
git init
git add .
git commit -m "Initial commit: Go microservices for retail"

echo ""
echo "2. Erstelle Repository auf GitHub..."
echo "   Gehe zu: https://github.com/new"
echo "   Repository Name: $REPO_NAME"
echo "   Beschreibung: Go microservices system for retail - Clean Architecture, Event-Driven Design"
echo "   Visibility: Public"
echo "   NICHT: README, .gitignore, oder License hinzufügen (haben wir schon)"
echo ""
read -p "Drücke Enter wenn das Repository erstellt wurde..."

echo ""
echo "3. Füge Remote hinzu..."
git remote add origin "https://github.com/$GITHUB_USER/$REPO_NAME.git" || git remote set-url origin "https://github.com/$GITHUB_USER/$REPO_NAME.git"

echo ""
echo "4. Pushe zum GitHub..."
git branch -M main
git push -u origin main

echo ""
echo "✅ Repository erfolgreich auf GitHub veröffentlicht!"
echo "   URL: https://github.com/$GITHUB_USER/$REPO_NAME"
