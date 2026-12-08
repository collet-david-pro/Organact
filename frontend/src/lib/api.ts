// Accès aux services Go. Les fonctions sont générées par Wails dans
// ./wailsjs (ne pas modifier ces fichiers : `make bindings` les régénère).
import * as Api from './wailsjs/go/app/App'
import { app } from './wailsjs/go/models'

export { Api }
export type Analyse = app.Analyse
export type AppInfo = app.AppInfo
