<script lang="ts">
  // Contrôle du dossier : écarts entre la base et les fichiers du dossier
  // Actes (modifications faites dans l'Explorateur), avec réparations.
  import { CircleCheck, FileQuestion, FileWarning, FileX2, Loader2, MoveRight, ShieldCheck } from '@lucide/svelte'
  import type { Component } from 'svelte'
  import { Api } from '../lib/api'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify } from '../lib/state.svelte'
  import { ged } from '../lib/wailsjs/go/models'

  let rapport = $state<ged.RapportIntegrite | null>(null)
  let enCours = $state(false)

  async function verifier(complet: boolean) {
    enCours = true
    try {
      rapport = await Api.VerifierIntegrite(complet)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = false
    }
  }
  void verifier(false)

  async function reparer(a: ged.Anomalie, action: string) {
    try {
      rapport = await Api.Reparer(a, action)
      notify('Réparation appliquée')
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  type Type = { titre: string; texte: string; icone: Component<{ size?: number; class?: string }>; actions: [string, string][] }
  const types: Record<string, Type> = {
    absent: { titre: 'Fichier supprimé', texte: "Le fichier n'est plus dans le dossier. Restaurez-le depuis une sauvegarde complète, ou confirmez la suppression.", icone: FileX2, actions: [['confirmer_suppression', 'Confirmer la suppression']] },
    deplace: { titre: 'Fichier déplacé ou renommé', texte: 'Le même fichier a été retrouvé ailleurs.', icone: MoveRight, actions: [['remettre', 'Remettre à sa place'], ['accepter_emplacement', 'Garder le nouvel emplacement']] },
    modifie: { titre: 'Fichier modifié', texte: 'Le contenu du fichier a changé depuis son rangement.', icone: FileWarning, actions: [['accepter_version', 'Garder la nouvelle version']] },
    inconnu: { titre: 'Fichier ajouté à la main', texte: "Ce fichier n'est pas connu d'Organ'act.", icone: FileQuestion, actions: [['ajouter_pj', "Ajouter comme pièce jointe de l'acte"], ['ignorer', 'Ignorer']] },
  }
</script>

<PageHeader title="Contrôle du dossier" subtitle="Organ'act compare ce qu'il a rangé aux fichiers du dossier Actes, pour repérer ce qui a été changé dans l'Explorateur.">
  {#snippet actions()}
    <button class="btn btn-secondary" disabled={enCours} onclick={() => verifier(true)} title="Relit tous les fichiers (plus long)">
      {#if enCours}<Loader2 size={16} class="animate-spin" />{:else}<ShieldCheck size={16} />{/if}Contrôle complet
    </button>
  {/snippet}
</PageHeader>

{#if rapport}
  <p class="mb-3 text-[12.5px] text-muted">
    Contrôle {rapport.complet ? 'complet' : 'rapide'} du {rapport.date} : {rapport.fichiers} fichier(s) en {rapport.duree}.
  </p>
  {#if rapport.anomalies.length === 0}
    <div class="card flex items-center gap-3 p-5 text-[13.5px]"><CircleCheck size={20} class="text-success" />Aucun écart : le dossier correspond à ce qu'Organ'act a rangé.</div>
  {:else}
    <div class="space-y-3">
      {#each rapport.anomalies as a (a.type + a.chemin)}
        {@const t = types[a.type]}
        {@const Icone = t.icone}
        <div class="card flex items-start gap-3 p-4 text-[13px]">
          <Icone size={18} class="mt-0.5 shrink-0 {a.type === 'absent' || a.type === 'modifie' ? 'text-warning' : 'text-info'}" />
          <div class="min-w-0 flex-1">
            <p class="font-semibold">{t.titre}{a.acte ? ` · acte ${a.acte}` : ''}</p>
            <p class="truncate font-mono text-[12px]" title={a.chemin}>{a.chemin}</p>
            {#if a.nouveauChemin}<p class="truncate font-mono text-[12px] text-info" title={a.nouveauChemin}>→ {a.nouveauChemin}</p>{/if}
            <p class="mt-1 text-muted">{t.texte}</p>
            {#if a.type === 'modifie' && a.signe}<p class="mt-1 text-warning">Document Dém'Act : sa signature électronique n'est plus valable dans cette version.</p>{/if}
            <div class="mt-2 flex flex-wrap gap-2">
              {#each t.actions as [action, libelle]}
                {#if !(action === 'ajouter_pj' && !a.acteId)}
                  <button class="btn btn-secondary btn-sm" onclick={() => reparer(a, action)}>{libelle}</button>
                {/if}
              {/each}
              {#if a.acteId}<button class="btn btn-ghost btn-sm" onclick={() => navigate('acte', { acteId: a.acteId })}>Voir l'acte</button>{/if}
              {#if a.type === 'absent'}<button class="btn btn-ghost btn-sm" onclick={() => navigate('sauvegardes')}>Sauvegardes</button>{/if}
            </div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
{:else}
  <div class="card flex items-center gap-3 p-5 text-[13.5px]"><Loader2 size={18} class="animate-spin text-primary" />Contrôle en cours…</div>
{/if}
