<script lang="ts">
  // Sauvegarde complète (archive ZIP), restauration, import des actes d'un
  // autre établissement depuis une sauvegarde, et corbeille.
  import { ArchiveRestore, DatabaseBackup, Download, Import, Loader2, RotateCcw, Trash2 } from '@lucide/svelte'
  import { Api, dateFr } from '../lib/api'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { confirm, notify } from '../lib/state.svelte'
  import { ged, store } from '../lib/wailsjs/go/models'

  let derniere = $state('')
  let enCours = $state('')
  let rapport = $state<ged.RapportImport | null>(null)
  let corbeille = $state<store.ElementCorbeille[]>([])

  async function charger() {
    try {
      derniere = (await Api.GetTableauDeBord()).derniereSauvegarde
      corbeille = await Api.ListeCorbeille()
    } catch (e) {
      notify(String(e), 'error')
    }
  }
  void charger()

  const joursDepuis = $derived(derniere ? Math.floor((Date.now() - new Date(derniere).getTime()) / 86400000) : -1)

  async function sauvegarder() {
    const dest = await Api.ChoisirDestinationSauvegarde()
    if (!dest) return
    enCours = 'sauvegarde'
    try {
      const m = await Api.SauvegardeComplete(dest)
      notify(`Sauvegarde complète enregistrée : ${m.actes} acte(s), ${m.documents} document(s)`)
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = ''
    }
  }

  const resume = (m: ged.ManifesteSauvegarde) =>
    `Sauvegarde du ${m.date} : ${m.actes} acte(s), ${m.documents} document(s)` +
    (m.etablissements?.length ? `\nÉtablissement(s) : ${m.etablissements.map((e) => `${e.nom} (${e.uai})`).join(', ')}` : '') +
    (m.aConvertir
      ? `\n\nElle a été faite avec une version précédente d'Organ'act${m.version ? ` (${m.version})` : ''} : ses données seront converties au format de cette version.`
      : '')

  async function restaurer() {
    const chemin = await Api.ChoisirArchive()
    if (!chemin) return
    try {
      const m = await Api.LireSauvegarde(chemin)
      const ok = await confirm({
        title: 'Restaurer cette sauvegarde ?',
        message: `${resume(m)}\n\nToutes les données actuelles seront remplacées. Elles sont d'abord mises de côté dans organact_donnees, au cas où.`,
        confirmLabel: 'Restaurer',
        danger: true,
        typeToConfirm: 'RESTAURER',
      })
      if (!ok) return
      enCours = 'restauration'
      await Api.RestaurerSauvegarde(chemin)
      notify('Sauvegarde restaurée')
      setTimeout(() => location.reload(), 800)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = ''
    }
  }

  async function importer() {
    const chemin = await Api.ChoisirArchive()
    if (!chemin) return
    try {
      const m = await Api.LireSauvegarde(chemin)
      const ok = await confirm({
        title: 'Importer les actes de cette sauvegarde ?',
        message: `${resume(m)}\n\nLes actes absents d'Organ'act sont ajoutés avec leurs documents ; ceux déjà présents ne sont pas modifiés.`,
        confirmLabel: 'Importer',
      })
      if (!ok) return
      enCours = 'import'
      rapport = await Api.ImporterSauvegarde(chemin)
      notify(`${rapport.actes} acte(s) importé(s)`)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = ''
    }
  }

  async function restaurerDocument(e: store.ElementCorbeille) {
    try {
      await Api.RestaurerCorbeille(e.id)
      notify(`« ${e.libelle} » restauré`)
      await charger()
    } catch (err) {
      notify(String(err), 'error')
    }
  }

  async function vider() {
    const ok = await confirm({ title: 'Vider la corbeille ?', message: `${corbeille.length} document(s) seront supprimés définitivement.`, confirmLabel: 'Vider', danger: true })
    if (!ok) return
    await Api.ViderCorbeille()
    notify('Corbeille vidée')
    await charger()
  }
</script>

<PageHeader title="Sauvegardes" subtitle="Une archive unique de toutes les données, à garder sur une clé USB ou un serveur de l'établissement." />

<div class="grid gap-4 lg:grid-cols-2">
  <div class="card space-y-4 p-5 text-[13px]">
    <h2 class="section-title flex items-center gap-2"><DatabaseBackup size={16} />Sauvegarde complète</h2>
    {#if joursDepuis < 0}
      <div class="alert alert-warning">Aucune sauvegarde complète n'a encore été faite.</div>
    {:else if joursDepuis > 30}
      <div class="alert alert-warning">Dernière sauvegarde complète le {dateFr(derniere)}, il y a {joursDepuis} jours.</div>
    {:else}
      <p>Dernière sauvegarde complète le <span class="font-medium">{dateFr(derniere)}</span>.</p>
    {/if}
    <p class="text-muted">L'archive contient la base, tous les documents rangés et les images de signature. Les fichiers d'origine ne sont pas modifiés.</p>
    <button class="btn btn-primary" disabled={enCours !== ''} onclick={sauvegarder}>
      {#if enCours === 'sauvegarde'}<Loader2 size={16} class="animate-spin" />Sauvegarde…{:else}<Download size={16} />Créer une sauvegarde complète…{/if}
    </button>
  </div>

  <div class="card space-y-4 p-5 text-[13px]">
    <h2 class="section-title flex items-center gap-2"><ArchiveRestore size={16} />Restaurer ou importer</h2>
    <div>
      <p class="font-medium">Restaurer une sauvegarde</p>
      <p class="text-muted">Remplace toutes les données par celles de l'archive (nouveau poste, retour en arrière).</p>
      <button class="btn btn-secondary mt-2" disabled={enCours !== ''} onclick={restaurer}>
        {#if enCours === 'restauration'}<Loader2 size={16} class="animate-spin" />{:else}<ArchiveRestore size={16} />{/if}Restaurer…
      </button>
    </div>
    <div class="border-t border-line pt-4">
      <p class="font-medium">Importer les actes d'une sauvegarde</p>
      <p class="text-muted">Ajoute les actes d'un autre établissement (cité scolaire) ou d'un ancien poste, sans toucher aux actes déjà présents.</p>
      <button class="btn btn-secondary mt-2" disabled={enCours !== ''} onclick={importer}>
        {#if enCours === 'import'}<Loader2 size={16} class="animate-spin" />{:else}<Import size={16} />{/if}Importer…
      </button>
      {#if rapport}
        <div class="alert alert-success mt-3 text-[12.5px]">
          {rapport.actes} acte(s) importé(s), {rapport.ignores} déjà présent(s), {rapport.documents} document(s) copié(s){rapport.dossiers ? `, ${rapport.dossiers} dossier(s)` : ''}.
          {#each rapport.problemes as p}<p class="text-warning">{p}</p>{/each}
        </div>
      {/if}
    </div>
  </div>

  <div class="card lg:col-span-2">
    <div class="flex items-center justify-between gap-3 px-5 pt-4 pb-2">
      <div>
        <h2 class="section-title flex items-center gap-2"><Trash2 size={16} />Corbeille</h2>
        <p class="hint">Documents retirés des actes. Ils restent restaurables tant que la corbeille n'est pas vidée.</p>
      </div>
      <button class="btn btn-danger-ghost btn-sm" disabled={corbeille.length === 0} onclick={vider}><Trash2 size={14} />Vider</button>
    </div>
    <table class="table w-full text-[13px]">
      <tbody>
        {#each corbeille as e (e.id)}
          <tr>
            <td>{e.libelle}</td>
            <td class="text-muted">{e.acte ? `acte ${e.acte}` : ''}</td>
            <td class="text-[12px] text-muted">retiré le {e.supprimeLe.slice(0, 16)}</td>
            <td class="text-right"><button class="btn btn-secondary btn-sm" onclick={() => restaurerDocument(e)}><RotateCcw size={14} />Restaurer</button></td>
          </tr>
        {:else}
          <tr><td class="py-5 text-center text-muted">La corbeille est vide.</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</div>
