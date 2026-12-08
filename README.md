# Anime Explorer

## Lancer le site avec l’API Go des favoris

Depuis la racine du projet, lancez :

```powershell
go run .
```

Ouvrez ensuite <http://127.0.0.1:8080>. Les appels à l’API Kitsu passent par `api.go` ; les favoris sont gérés dans `favoris.go`, stockés dans `data/favoris.json` et isolés par navigateur grâce à un cookie de session.

Le site GitHub Pages reste statique et ne peut pas exécuter les API Go. Pour utiliser les données Kitsu et les favoris en ligne, il faudra héberger également le serveur Go.