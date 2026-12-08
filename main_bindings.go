//go:build bindings

package main

// Compilé uniquement pour la génération des liaisons JavaScript (tag
// « bindings ») : main n'ouvre alors aucune fenêtre ni dossier de travail.
func init() { bindingsOnly = true }
