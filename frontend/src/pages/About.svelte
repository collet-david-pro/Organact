<script lang="ts">
  // À propos : version, licence, dossier de stockage, mode découverte.
  import { FolderOpen, Sparkles } from '@lucide/svelte'
  import { Api, type AppInfo } from '../lib/api'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { demarrerDecouverte, quitterDecouverte } from '../lib/decouverte'
  import { confirm, notify } from '../lib/state.svelte'

  let info = $state<AppInfo | null>(null)
  void Api.GetAppInfo().then((i) => (info = i))

  async function changerDossier() {
    const ok = await confirm({
      title: 'Changer de dossier des données',
      message:
        "Organ'act ouvrira le dossier choisi : un dossier vide pour repartir de zéro, ou un dossier Organ'act existant. Les données du dossier actuel restent où elles sont. Pour les déplacer, fermez d'abord Organ'act, déplacez le dossier complet dans l'Explorateur, puis choisissez-le ici.",
      confirmLabel: 'Choisir le dossier',
    })
    if (!ok) return
    const dir = await Api.ChoisirDossierStockage()
    if (!dir) return
    try {
      await Api.DefinirStockage(dir)
      location.reload()
    } catch (e) {
      notify(String(e), 'error')
    }
  }
</script>

<PageHeader title="À propos" />

<div class="max-w-2xl space-y-4">
  <div class="card space-y-3 p-6 text-[13.5px]">
    <p><span class="font-semibold">Organ'act</span> version {info?.version}{info?.installee ? ' (installée)' : ' (portable)'}</p>
    <p class="text-muted">
      Rangement et suivi des actes administratifs issus de Dém'Act. Fonctionne entièrement hors ligne : aucune donnée ne quitte ce poste.
    </p>
    <p>Logiciel libre distribué sous licence MIT.</p>
  </div>

  <div class="card space-y-3 p-6 text-[13.5px]">
    <h2 class="section-title flex items-center gap-2"><FolderOpen size={15} />Dossier des données</h2>
    <p class="font-mono break-all">{info?.stockage || 'pas encore choisi'}</p>
    {#if info?.decouverte}<p class="alert alert-warning">Mode découverte : vos données restent dans ce dossier, intactes, et reviennent en quittant le mode découverte.</p>{/if}
    {#if info?.installee}
      <p class="text-muted">Les actes, leurs pièces jointes et la base d'Organ'act sont rangés dans ce dossier.</p>
      <button class="btn btn-secondary btn-sm" disabled={info.decouverte} onclick={changerDossier}>Changer de dossier…</button>
    {:else}
      <p class="text-muted">Version portable : les données sont rangées à côté de organact.exe. Déplacez le dossier complet pour changer de poste.</p>
    {/if}
  </div>

  <div class="card space-y-3 p-6 text-[13.5px]">
    <h2 class="section-title flex items-center gap-2"><Sparkles size={15} />Mode découverte</h2>
    <p class="text-muted">
      Pour essayer Organ'act ou le montrer à un collègue : une quinzaine d'actes fictifs remplacent le temps de l'essai vos données, qui ne sont pas touchées.
    </p>
    {#if info?.decouverte}
      <button class="btn btn-secondary btn-sm" onclick={quitterDecouverte}>Quitter le mode découverte</button>
    {:else}
      <button class="btn btn-secondary btn-sm" onclick={demarrerDecouverte}>Découvrir avec des actes fictifs</button>
    {/if}
  </div>
</div>
