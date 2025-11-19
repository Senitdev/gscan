# gscan - Git Secret Scanner

`gscan` est un outil **CLI open-source écrit en Go** permettant de détecter automatiquement des secrets (tokens, clés API, mots de passe) présents dans un dépôt Git.

Il peut analyser :
- les fichiers actuels du projet
- l’historique Git complet (`git log -p`)
- et fournir un rapport clair ou en JSON (idéal pour CI/CD)

---

## ✨ Fonctionnalités

- 🔍 **Scan des fichiers du répertoire**
- 🕒 **Scan de l’historique Git**
- 🧠 **Détection intelligente des secrets** via expressions régulières (AWS, GitHub, Stripe, etc.)
- 📦 **Sortie JSON** pour intégration dans pipelines CI/CD
- 🚀 **Ultra rapide** grâce à la simplicité et performance de Go
- 🔒 Ne stocke aucune donnée, tout est local

---

## 📦 Installation

Assurez-vous d’avoir Go 1.20+.

```bash
go install github.com/Senitdev/gscan
```

L'exécutable sera installé dans `~/go/bin`.

````
Sur Windows n'oubliez pas d'ajouter gscan sur les variable d'environnement

---

## 🚀 Utilisation

### ▶️ Scanner le dossier actuel
```bash
gscan scan
```

### ▶️ Scanner l’historique Git complet
```bash
gscan scan --history
```

### ▶️ Sortie JSON (parfait pour CI)
```bash
gscan scan --json
```

### 📌 Exemple de sortie
```
🔍 Secrets detected:
- [aws_access_key] config/prod.env:12 → AWS_ACCESS_KEY_ID=AKIA...
- [github_token] src/api/handler.go:88 → ghp_...
```

---

## 📁 Structure du projet

```
gscan/
├── cmd/
│   ├── root.go
│   └── scan.go
├── internal/
│   ├── scanner/
│   │   ├── detector.go
│   │   ├── file_scanner.go
│   │   ├── git_scanner.go
│   │   └── scanner.go
│   └── model/
│       └── secret.go
├── main.go
└── README.md
```

---

## 🔧 Patterns détectés

Par défaut, `gscan` détecte notamment :

- `AKIA[0-9A-Z]{16}` → clés AWS
- `ghp_[A-Za-z0-9]{36}` → tokens GitHub
- `sk_live_[A-Za-z0-9]{24}` → clés Stripe
- `(?i)(password|secret|token)[=:][^\s]+` → secrets génériques

Les patterns peuvent être étendus dans une prochaine version via un fichier YAML.

---

## 🛠 Développement

Cloner le repo :
```bash
git clone https://github.com/Senitdev/gscan
cd gscan
```

Lancer en mode développement :
```bash
go run main.go scan
```

---

## 🧪 Tests

```bash
go test ./...


